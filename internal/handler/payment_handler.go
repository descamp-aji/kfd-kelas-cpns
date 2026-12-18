package handler

import (
	"io"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/kelas-cpns/api/internal/domain"
	"github.com/kelas-cpns/api/internal/middleware"
	"github.com/kelas-cpns/api/internal/service"
)

type PaymentHandler struct {
	payments *service.PaymentService
}

func NewPaymentHandler(payments *service.PaymentService) *PaymentHandler {
	return &PaymentHandler{payments: payments}
}

func (h *PaymentHandler) Checkout(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	courseID, err := ParseUint64Param(r, "courseId")
	if err != nil {
		HandleError(w, err)
		return
	}

	var req domain.CheckoutRequest
	if r.Body != nil && r.ContentLength != 0 {
		if err := DecodeJSON(r, &req); err != nil {
			WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON payload")
			return
		}
	}

	res, err := h.payments.Checkout(r.Context(), *claims, courseID, req)
	if err != nil {
		HandleError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, res)
}

func (h *PaymentHandler) ConfirmManual(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	invoiceCode := chi.URLParam(r, "invoiceCode")
	var req domain.ConfirmPaymentRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON payload")
		return
	}

	payment, err := h.payments.ConfirmManualPayment(r.Context(), *claims, invoiceCode, req)
	if err != nil {
		HandleError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, payment)
}

func (h *PaymentHandler) AdminListPayments(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	var statusFilter *domain.PaymentStatus
	if rawStatus := r.URL.Query().Get("status"); rawStatus != "" {
		st := domain.PaymentStatus(rawStatus)
		statusFilter = &st
	}

	payments, err := h.payments.ListPayments(r.Context(), *claims, statusFilter, limit, offset)
	if err != nil {
		HandleError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, payments)
}

func (h *PaymentHandler) AdminVerifyPayment(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	paymentID, err := ParseUint64Param(r, "paymentId")
	if err != nil {
		HandleError(w, err)
		return
	}

	var req domain.VerifyPaymentRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON payload")
		return
	}

	payment, err := h.payments.VerifyPayment(r.Context(), *claims, paymentID, req)
	if err != nil {
		HandleError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, payment)
}

func (h *PaymentHandler) Webhook(w http.ResponseWriter, r *http.Request) {
	const maxWebhookBytes = 1 << 20 // 1 MiB
	rawBody, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBytes))
	if err != nil {
		WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "unable to read request body")
		return
	}

	signature := r.Header.Get("X-Webhook-Signature")
	payment, err := h.payments.HandleWebhook(r.Context(), rawBody, signature)
	if err != nil {
		HandleError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, payment)
}
