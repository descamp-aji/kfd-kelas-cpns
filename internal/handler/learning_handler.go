package handler

import (
	"net/http"

	"github.com/kelas-cpns/api/internal/middleware"
	"github.com/kelas-cpns/api/internal/service"
)

type LearningHandler struct {
	learning *service.LearningService
}

func NewLearningHandler(learning *service.LearningService) *LearningHandler {
	return &LearningHandler{learning: learning}
}

func (h *LearningHandler) GetLesson(w http.ResponseWriter, r *http.Request) {
	lessonID, err := ParseUint64Param(r, "lessonId")
	if err != nil {
		HandleError(w, err)
		return
	}

	claims, _ := middleware.ClaimsFromContext(r.Context())
	lesson, err := h.learning.GetLesson(r.Context(), claims, lessonID)
	if err != nil {
		HandleError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, lesson)
}

func (h *LearningHandler) CompleteLesson(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	lessonID, err := ParseUint64Param(r, "lessonId")
	if err != nil {
		HandleError(w, err)
		return
	}

	res, err := h.learning.CompleteLesson(r.Context(), *claims, lessonID)
	if err != nil {
		HandleError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, res)
}
