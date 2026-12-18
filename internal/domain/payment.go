package domain

import (
	"context"
	"time"
)

type PaymentMethod string

const (
	PaymentMethodManualTransfer PaymentMethod = "manual_transfer"
	PaymentMethodGateway        PaymentMethod = "gateway"
)

type PaymentStatus string

const (
	PaymentStatusPending             PaymentStatus = "pending"
	PaymentStatusWaitingVerification PaymentStatus = "waiting_verification"
	PaymentStatusPaid                PaymentStatus = "paid"
	PaymentStatusFailed              PaymentStatus = "failed"
	PaymentStatusExpired             PaymentStatus = "expired"
)

type Payment struct {
	ID               uint64        `json:"id"`
	UserID           uint64        `json:"user_id"`
	CourseID         uint64        `json:"course_id"`
	EnrollmentID     uint64        `json:"enrollment_id"`
	InvoiceCode      string        `json:"invoice_code"`
	Amount           uint64        `json:"amount"`
	PaymentMethod    PaymentMethod `json:"payment_method"`
	ProofURL         *string       `json:"proof_url,omitempty"`
	GatewayReference *string       `json:"gateway_reference,omitempty"`
	Status           PaymentStatus `json:"status"`
	VerifiedBy       *uint64       `json:"verified_by,omitempty"`
	PaidAt           *time.Time    `json:"paid_at,omitempty"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
}

type CheckoutRequest struct {
	PaymentMethod PaymentMethod `json:"payment_method"`
}

type CheckoutResponse struct {
	Enrollment      Enrollment `json:"enrollment"`
	Payment         *Payment   `json:"payment,omitempty"`
	PaymentRedirect string     `json:"payment_redirect,omitempty"`
	Instructions    string     `json:"instructions,omitempty"`
}

type ConfirmPaymentRequest struct {
	ProofURL string `json:"proof_url"`
}

type VerifyPaymentRequest struct {
	Approve bool   `json:"approve"`
	Notes   string `json:"notes,omitempty"`
}

type PaymentWebhookPayload struct {
	InvoiceCode      string        `json:"invoice_code"`
	GatewayReference string        `json:"gateway_reference"`
	Status           PaymentStatus `json:"status"`
	Amount           uint64        `json:"amount"`
}

type GatewayInvoiceRequest struct {
	InvoiceCode string
	Amount      uint64
	CourseTitle string
	UserID      uint64
}

type GatewayInvoiceResult struct {
	Method           PaymentMethod
	GatewayReference *string
	RedirectURL      string
	Instructions     string
}

// PaymentGateway abstracts manual transfer (MVP) and third-party gateways (Midtrans/Xendit).
type PaymentGateway interface {
	CreateInvoice(ctx context.Context, req GatewayInvoiceRequest) (*GatewayInvoiceResult, error)
	VerifyWebhookSignature(rawBody []byte, signature string) error
}
