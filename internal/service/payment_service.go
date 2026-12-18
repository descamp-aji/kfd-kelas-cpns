package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/kelas-cpns/api/internal/domain"
)

type PaymentService struct {
	txManager   domain.TxManager
	courses     domain.CourseRepository
	enrollments domain.EnrollmentRepository
	payments    domain.PaymentRepository
	gateway     domain.PaymentGateway
}

func NewPaymentService(
	txManager domain.TxManager,
	courses domain.CourseRepository,
	enrollments domain.EnrollmentRepository,
	payments domain.PaymentRepository,
	gateway domain.PaymentGateway,
) *PaymentService {
	return &PaymentService{
		txManager:   txManager,
		courses:     courses,
		enrollments: enrollments,
		payments:    payments,
		gateway:     gateway,
	}
}

// Checkout enrolls a user into a course: immediate active enrollment if free,
// or pending enrollment + pending invoice in one SQL transaction if paid.
func (s *PaymentService) Checkout(ctx context.Context, actor domain.AuthClaims, courseID uint64, _ domain.CheckoutRequest) (*domain.CheckoutResponse, error) {
	course, err := s.courses.GetByID(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if !course.IsPublished {
		return nil, domain.NewNotFoundError("course")
	}

	var response domain.CheckoutResponse
	err = s.txManager.WithTx(ctx, func(txCtx context.Context) error {
		existing, err := s.enrollments.GetByUserAndCourseForUpdate(txCtx, actor.UserID, courseID)
		if err != nil && !errors.Is(err, domain.ErrNotFound) {
			return err
		}
		if existing != nil && existing.Status == domain.EnrollmentStatusActive {
			return domain.NewConflictError("you already have an active enrollment for this course")
		}

		// Free course: activate enrollment immediately.
		if course.Price == 0 {
			now := time.Now().UTC()
			if existing == nil {
				enr := &domain.Enrollment{
					UserID:     actor.UserID,
					CourseID:   courseID,
					Status:     domain.EnrollmentStatusActive,
					EnrolledAt: &now,
				}
				if err := s.enrollments.Create(txCtx, enr); err != nil {
					return err
				}
				response.Enrollment = *enr
			} else {
				if err := s.enrollments.UpdateStatus(txCtx, existing.ID, domain.EnrollmentStatusActive, true); err != nil {
					return err
				}
				existing.Status = domain.EnrollmentStatusActive
				existing.EnrolledAt = &now
				response.Enrollment = *existing
			}
			return nil
		}

		// Paid course: ensure pending enrollment and create pending payment invoice atomically.
		var enrollment *domain.Enrollment
		if existing == nil {
			enrollment = &domain.Enrollment{
				UserID:   actor.UserID,
				CourseID: courseID,
				Status:   domain.EnrollmentStatusPending,
			}
			if err := s.enrollments.Create(txCtx, enrollment); err != nil {
				return err
			}
		} else {
			if existing.Status != domain.EnrollmentStatusPending {
				if err := s.enrollments.UpdateStatus(txCtx, existing.ID, domain.EnrollmentStatusPending, false); err != nil {
					return err
				}
				existing.Status = domain.EnrollmentStatusPending
			}
			enrollment = existing
		}

		invoiceCode, err := generateInvoiceCode()
		if err != nil {
			return err
		}

		gwResult, err := s.gateway.CreateInvoice(txCtx, domain.GatewayInvoiceRequest{
			InvoiceCode: invoiceCode,
			Amount:      course.Price,
			CourseTitle: course.Title,
			UserID:      actor.UserID,
		})
		if err != nil {
			return err
		}

		pay := &domain.Payment{
			UserID:           actor.UserID,
			CourseID:         courseID,
			EnrollmentID:     enrollment.ID,
			InvoiceCode:      invoiceCode,
			Amount:           course.Price,
			PaymentMethod:    gwResult.Method,
			GatewayReference: gwResult.GatewayReference,
			Status:           domain.PaymentStatusPending,
		}
		if err := s.payments.Create(txCtx, pay); err != nil {
			return err
		}

		response.Enrollment = *enrollment
		response.Payment = pay
		response.PaymentRedirect = gwResult.RedirectURL
		response.Instructions = gwResult.Instructions
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &response, nil
}

// ConfirmManualPayment allows the invoice owner to upload transfer proof.
func (s *PaymentService) ConfirmManualPayment(ctx context.Context, actor domain.AuthClaims, invoiceCode string, req domain.ConfirmPaymentRequest) (*domain.Payment, error) {
	invoiceCode = strings.TrimSpace(invoiceCode)
	proofURL := strings.TrimSpace(req.ProofURL)
	if invoiceCode == "" {
		return nil, domain.NewValidationError("invoice code is required")
	}
	if !isValidHTTPURL(proofURL) {
		return nil, domain.NewValidationError("proof_url must be a valid http or https URL")
	}

	payment, err := s.payments.GetByInvoiceCode(ctx, invoiceCode)
	if err != nil {
		return nil, err
	}

	// IDOR protection: only the owner of the invoice (or admin) may confirm it.
	if actor.Role != domain.RoleAdmin && payment.UserID != actor.UserID {
		return nil, domain.NewForbiddenError("you cannot confirm another user's invoice")
	}

	if payment.Status != domain.PaymentStatusPending && payment.Status != domain.PaymentStatusFailed {
		return nil, domain.NewConflictError("invoice cannot be confirmed in its current status")
	}

	if err := s.payments.UpdateProofAndStatus(ctx, payment.ID, proofURL, domain.PaymentStatusWaitingVerification); err != nil {
		return nil, err
	}
	payment.ProofURL = &proofURL
	payment.Status = domain.PaymentStatusWaitingVerification
	return payment, nil
}

// VerifyPayment allows an admin to approve or reject a manual transfer inside a single SQL transaction.
func (s *PaymentService) VerifyPayment(ctx context.Context, actor domain.AuthClaims, paymentID uint64, req domain.VerifyPaymentRequest) (*domain.Payment, error) {
	if actor.Role != domain.RoleAdmin {
		return nil, domain.NewForbiddenError("only admin can verify payments")
	}

	var updated *domain.Payment
	err := s.txManager.WithTx(ctx, func(txCtx context.Context) error {
		payment, err := s.payments.GetByIDForUpdate(txCtx, paymentID)
		if err != nil {
			return err
		}

		if payment.Status != domain.PaymentStatusWaitingVerification {
			return domain.NewConflictError("payment is not awaiting verification")
		}

		if req.Approve {
			if err := s.payments.UpdateVerification(txCtx, payment.ID, domain.PaymentStatusPaid, actor.UserID, true); err != nil {
				return err
			}
			if err := s.enrollments.UpdateStatus(txCtx, payment.EnrollmentID, domain.EnrollmentStatusActive, true); err != nil {
				return err
			}
			now := time.Now().UTC()
			payment.Status = domain.PaymentStatusPaid
			payment.VerifiedBy = &actor.UserID
			payment.PaidAt = &now
		} else {
			if err := s.payments.UpdateVerification(txCtx, payment.ID, domain.PaymentStatusFailed, actor.UserID, false); err != nil {
				return err
			}
			payment.Status = domain.PaymentStatusFailed
			payment.VerifiedBy = &actor.UserID
		}

		updated = payment
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

// HandleWebhook verifies the gateway signature and processes callbacks idempotently in a SQL transaction.
func (s *PaymentService) HandleWebhook(ctx context.Context, rawBody []byte, signature string) (*domain.Payment, error) {
	if err := s.gateway.VerifyWebhookSignature(rawBody, signature); err != nil {
		return nil, domain.NewUnauthorizedError("invalid webhook signature")
	}

	var payload domain.PaymentWebhookPayload
	if err := json.Unmarshal(rawBody, &payload); err != nil {
		return nil, domain.NewValidationError("invalid webhook JSON payload")
	}
	if strings.TrimSpace(payload.InvoiceCode) == "" {
		return nil, domain.NewValidationError("invoice_code is required")
	}

	var result *domain.Payment
	err := s.txManager.WithTx(ctx, func(txCtx context.Context) error {
		payment, err := s.payments.GetByInvoiceCodeForUpdate(txCtx, payload.InvoiceCode)
		if err != nil {
			return err
		}

		// Idempotency: if already paid, safely acknowledge duplicate webhook notifications.
		if payment.Status == domain.PaymentStatusPaid {
			result = payment
			return nil
		}

		if payload.Amount > 0 && payload.Amount != payment.Amount {
			return domain.NewValidationError("webhook amount does not match invoice amount")
		}

		switch payload.Status {
		case domain.PaymentStatusPaid:
			if err := s.payments.UpdateGatewayPaid(txCtx, payment.ID, domain.PaymentStatusPaid, payload.GatewayReference, true); err != nil {
				return err
			}
			if err := s.enrollments.UpdateStatus(txCtx, payment.EnrollmentID, domain.EnrollmentStatusActive, true); err != nil {
				return err
			}
			now := time.Now().UTC()
			payment.Status = domain.PaymentStatusPaid
			payment.GatewayReference = &payload.GatewayReference
			payment.PaidAt = &now
		case domain.PaymentStatusFailed, domain.PaymentStatusExpired:
			if err := s.payments.UpdateGatewayPaid(txCtx, payment.ID, payload.Status, payload.GatewayReference, false); err != nil {
				return err
			}
			payment.Status = payload.Status
			payment.GatewayReference = &payload.GatewayReference
		default:
			return domain.NewValidationError("unsupported webhook payment status")
		}

		result = payment
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ListPayments returns payment records for the admin verification dashboard.
func (s *PaymentService) ListPayments(ctx context.Context, actor domain.AuthClaims, status *domain.PaymentStatus, limit, offset int) ([]domain.Payment, error) {
	if actor.Role != domain.RoleAdmin {
		return nil, domain.NewForbiddenError("only admin can list payments")
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.payments.List(ctx, status, limit, offset)
}

func generateInvoiceCode() (string, error) {
	buf := make([]byte, 4)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return fmt.Sprintf("INV-%s-%s", time.Now().UTC().Format("20060102"), strings.ToUpper(hex.EncodeToString(buf))), nil
}

func isValidHTTPURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}
