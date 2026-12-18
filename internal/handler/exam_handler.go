package handler

import (
	"net/http"

	"github.com/kelas-cpns/api/internal/domain"
	"github.com/kelas-cpns/api/internal/middleware"
	"github.com/kelas-cpns/api/internal/service"
)

type ExamHandler struct {
	exams *service.ExamService
}

func NewExamHandler(exams *service.ExamService) *ExamHandler {
	return &ExamHandler{exams: exams}
}

func (h *ExamHandler) ListByCourse(w http.ResponseWriter, r *http.Request) {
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

	pkgs, err := h.exams.ListByCourse(r.Context(), *claims, courseID)
	if err != nil {
		HandleError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, pkgs)
}

func (h *ExamHandler) CreatePackage(w http.ResponseWriter, r *http.Request) {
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

	var req domain.CreateExamPackageRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON payload")
		return
	}

	pkg, err := h.exams.CreatePackage(r.Context(), *claims, courseID, req)
	if err != nil {
		HandleError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, pkg)
}

func (h *ExamHandler) CreateQuestion(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	examID, err := ParseUint64Param(r, "examId")
	if err != nil {
		HandleError(w, err)
		return
	}

	var req domain.CreateExamQuestionRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON payload")
		return
	}

	q, err := h.exams.CreateQuestion(r.Context(), *claims, examID, req)
	if err != nil {
		HandleError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, q)
}

func (h *ExamHandler) StartAttempt(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	examID, err := ParseUint64Param(r, "examId")
	if err != nil {
		HandleError(w, err)
		return
	}

	res, err := h.exams.StartAttempt(r.Context(), *claims, examID)
	if err != nil {
		HandleError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, res)
}

func (h *ExamHandler) SubmitAttempt(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
		return
	}

	attemptID, err := ParseUint64Param(r, "attemptId")
	if err != nil {
		HandleError(w, err)
		return
	}

	var req domain.SubmitAttemptRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid JSON payload")
		return
	}

	res, err := h.exams.SubmitAttempt(r.Context(), *claims, attemptID, req)
	if err != nil {
		HandleError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, res)
}
