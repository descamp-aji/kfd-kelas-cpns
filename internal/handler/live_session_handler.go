package handler

import (
	"net/http"

	"github.com/kelas-cpns/api/internal/domain"
	"github.com/kelas-cpns/api/internal/middleware"
	"github.com/kelas-cpns/api/internal/service"
)

type LiveSessionHandler struct {
	sessions *service.LiveSessionService
}

func NewLiveSessionHandler(sessions *service.LiveSessionService) *LiveSessionHandler {
	return &LiveSessionHandler{sessions: sessions}
}

func (h *LiveSessionHandler) ListByCourse(w http.ResponseWriter, r *http.Request) {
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

	sessions, err := h.sessions.ListByCourse(r.Context(), *claims, courseID)
	if err != nil {
		HandleError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, sessions)
}

func (h *LiveSessionHandler) Create(w http.ResponseWriter, r *http.Request) {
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

	var req domain.CreateLiveSessionRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON payload")
		return
	}

	session, err := h.sessions.Create(r.Context(), *claims, courseID, req)
	if err != nil {
		HandleError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, session)
}
