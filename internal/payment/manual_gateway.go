package payment

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/kelas-cpns/api/internal/domain"
)

// ManualTransferGateway implements domain.PaymentGateway for MVP bank transfer
// and provides HMAC-SHA256 signature verification ready for gateway webhooks.
type ManualTransferGateway struct {
	webhookSecret string
}

func NewManualTransferGateway(webhookSecret string) *ManualTransferGateway {
	return &ManualTransferGateway{webhookSecret: webhookSecret}
}

func (g *ManualTransferGateway) CreateInvoice(_ context.Context, req domain.GatewayInvoiceRequest) (*domain.GatewayInvoiceResult, error) {
	instructions := fmt.Sprintf(
		"Transfer Rp %d ke rekening Bank Mandiri 123-000-4567890 a.n. Kelas CPNS Nusantara dengan berita acara %s, lalu unggah bukti transfer.",
		req.Amount, req.InvoiceCode,
	)
	return &domain.GatewayInvoiceResult{
		Method:       domain.PaymentMethodManualTransfer,
		Instructions: instructions,
	}, nil
}

// VerifyWebhookSignature validates X-Webhook-Signature using constant-time HMAC-SHA256 comparison.
func (g *ManualTransferGateway) VerifyWebhookSignature(rawBody []byte, signature string) error {
	sig := strings.TrimSpace(signature)
	sig = strings.TrimPrefix(sig, "sha256=")
	if sig == "" || g.webhookSecret == "" {
		return domain.ErrInvalidSignature
	}

	mac := hmac.New(sha256.New, []byte(g.webhookSecret))
	mac.Write(rawBody)
	expected := hex.EncodeToString(mac.Sum(nil))

	if !hmac.Equal([]byte(strings.ToLower(sig)), []byte(expected)) {
		return domain.ErrInvalidSignature
	}
	return nil
}
