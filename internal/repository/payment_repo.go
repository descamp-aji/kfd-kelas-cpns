package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/kelas-cpns/api/internal/domain"
)

type PaymentRepo struct {
	db *sql.DB
}

func NewPaymentRepo(db *sql.DB) *PaymentRepo {
	return &PaymentRepo{db: db}
}

func (r *PaymentRepo) Create(ctx context.Context, p *domain.Payment) error {
	const query = `
		INSERT INTO payments (
			user_id, course_id, enrollment_id, invoice_code, amount,
			payment_method, proof_url, gateway_reference, status
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`

	res, err := executor(ctx, r.db).ExecContext(
		ctx, query,
		p.UserID, p.CourseID, p.EnrollmentID, p.InvoiceCode, p.Amount,
		p.PaymentMethod, p.ProofURL, p.GatewayReference, p.Status,
	)
	if err != nil {
		if isDuplicateEntry(err) {
			return domain.NewConflictError("invoice code already exists")
		}
		return fmt.Errorf("create payment: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("create payment last insert id: %w", err)
	}
	p.ID = uint64(id)
	return nil
}

func (r *PaymentRepo) GetByIDForUpdate(ctx context.Context, id uint64) (*domain.Payment, error) {
	const query = `
		SELECT id, user_id, course_id, enrollment_id, invoice_code, amount,
			payment_method, proof_url, gateway_reference, status, verified_by, paid_at, created_at, updated_at
		FROM payments
		WHERE id = ?
		FOR UPDATE`
	return r.scanOne(ctx, query, id)
}

func (r *PaymentRepo) GetByInvoiceCode(ctx context.Context, invoiceCode string) (*domain.Payment, error) {
	const query = `
		SELECT id, user_id, course_id, enrollment_id, invoice_code, amount,
			payment_method, proof_url, gateway_reference, status, verified_by, paid_at, created_at, updated_at
		FROM payments
		WHERE invoice_code = ?`
	return r.scanOne(ctx, query, invoiceCode)
}

func (r *PaymentRepo) GetByInvoiceCodeForUpdate(ctx context.Context, invoiceCode string) (*domain.Payment, error) {
	const query = `
		SELECT id, user_id, course_id, enrollment_id, invoice_code, amount,
			payment_method, proof_url, gateway_reference, status, verified_by, paid_at, created_at, updated_at
		FROM payments
		WHERE invoice_code = ?
		FOR UPDATE`
	return r.scanOne(ctx, query, invoiceCode)
}

func (r *PaymentRepo) scanOne(ctx context.Context, query string, arg any) (*domain.Payment, error) {
	var p domain.Payment
	var proofURL, gatewayRef sql.NullString
	var verifiedBy sql.NullInt64
	var paidAt sql.NullTime

	err := executor(ctx, r.db).QueryRowContext(ctx, query, arg).Scan(
		&p.ID, &p.UserID, &p.CourseID, &p.EnrollmentID, &p.InvoiceCode, &p.Amount,
		&p.PaymentMethod, &proofURL, &gatewayRef, &p.Status, &verifiedBy, &paidAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.NewNotFoundError("payment")
	}
	if err != nil {
		return nil, fmt.Errorf("get payment: %w", err)
	}
	if proofURL.Valid {
		p.ProofURL = &proofURL.String
	}
	if gatewayRef.Valid {
		p.GatewayReference = &gatewayRef.String
	}
	if verifiedBy.Valid && verifiedBy.Int64 > 0 {
		v := uint64(verifiedBy.Int64)
		p.VerifiedBy = &v
	}
	if paidAt.Valid {
		p.PaidAt = &paidAt.Time
	}
	return &p, nil
}

func (r *PaymentRepo) List(ctx context.Context, status *domain.PaymentStatus, limit, offset int) ([]domain.Payment, error) {
	var (
		rows *sql.Rows
		err  error
	)
	if status != nil && *status != "" {
		const query = `
			SELECT id, user_id, course_id, enrollment_id, invoice_code, amount,
				payment_method, proof_url, gateway_reference, status, verified_by, paid_at, created_at, updated_at
			FROM payments
			WHERE status = ?
			ORDER BY created_at DESC, id DESC
			LIMIT ? OFFSET ?`
		rows, err = executor(ctx, r.db).QueryContext(ctx, query, *status, limit, offset)
	} else {
		const query = `
			SELECT id, user_id, course_id, enrollment_id, invoice_code, amount,
				payment_method, proof_url, gateway_reference, status, verified_by, paid_at, created_at, updated_at
			FROM payments
			ORDER BY created_at DESC, id DESC
			LIMIT ? OFFSET ?`
		rows, err = executor(ctx, r.db).QueryContext(ctx, query, limit, offset)
	}
	if err != nil {
		return nil, fmt.Errorf("list payments: %w", err)
	}
	defer rows.Close()

	payments := make([]domain.Payment, 0)
	for rows.Next() {
		var p domain.Payment
		var proofURL, gatewayRef sql.NullString
		var verifiedBy sql.NullInt64
		var paidAt sql.NullTime
		if err := rows.Scan(
			&p.ID, &p.UserID, &p.CourseID, &p.EnrollmentID, &p.InvoiceCode, &p.Amount,
			&p.PaymentMethod, &proofURL, &gatewayRef, &p.Status, &verifiedBy, &paidAt, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan payment: %w", err)
		}
		if proofURL.Valid {
			p.ProofURL = &proofURL.String
		}
		if gatewayRef.Valid {
			p.GatewayReference = &gatewayRef.String
		}
		if verifiedBy.Valid && verifiedBy.Int64 > 0 {
			v := uint64(verifiedBy.Int64)
			p.VerifiedBy = &v
		}
		if paidAt.Valid {
			p.PaidAt = &paidAt.Time
		}
		payments = append(payments, p)
	}
	return payments, rows.Err()
}

func (r *PaymentRepo) UpdateProofAndStatus(ctx context.Context, id uint64, proofURL string, status domain.PaymentStatus) error {
	const query = `UPDATE payments SET proof_url = ?, status = ? WHERE id = ?`
	res, err := executor(ctx, r.db).ExecContext(ctx, query, proofURL, status, id)
	if err != nil {
		return fmt.Errorf("update payment proof: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update payment proof rows affected: %w", err)
	}
	if affected == 0 {
		return domain.NewNotFoundError("payment")
	}
	return nil
}

func (r *PaymentRepo) UpdateVerification(ctx context.Context, id uint64, status domain.PaymentStatus, verifiedBy uint64, setPaidAt bool) error {
	var query string
	if setPaidAt {
		query = `UPDATE payments SET status = ?, verified_by = ?, paid_at = NOW() WHERE id = ?`
	} else {
		query = `UPDATE payments SET status = ?, verified_by = ? WHERE id = ?`
	}
	res, err := executor(ctx, r.db).ExecContext(ctx, query, status, verifiedBy, id)
	if err != nil {
		return fmt.Errorf("update payment verification: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update payment verification rows affected: %w", err)
	}
	if affected == 0 {
		return domain.NewNotFoundError("payment")
	}
	return nil
}

func (r *PaymentRepo) UpdateGatewayPaid(ctx context.Context, id uint64, status domain.PaymentStatus, gatewayRef string, setPaidAt bool) error {
	var query string
	if setPaidAt {
		query = `UPDATE payments SET status = ?, gateway_reference = ?, paid_at = NOW() WHERE id = ?`
	} else {
		query = `UPDATE payments SET status = ?, gateway_reference = ? WHERE id = ?`
	}
	res, err := executor(ctx, r.db).ExecContext(ctx, query, status, gatewayRef, id)
	if err != nil {
		return fmt.Errorf("update gateway payment: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update gateway payment rows affected: %w", err)
	}
	if affected == 0 {
		return domain.NewNotFoundError("payment")
	}
	return nil
}
