package handler

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	"golang.org/x/time/rate"

	"github.com/kelas-cpns/api/internal/domain"
	"github.com/kelas-cpns/api/internal/middleware"
)

type RouterDeps struct {
	Logger             *slog.Logger
	JWTSecret          string
	CORSAllowedOrigins []string
	AuthHandler        *AuthHandler
	CourseHandler      *CourseHandler
	LearningHandler    *LearningHandler
	PaymentHandler     *PaymentHandler
	LiveSessionHandler *LiveSessionHandler
	ExamHandler        *ExamHandler
}

// NewRouter builds the HTTP router with authentication, RBAC, logging, recovery, and rate limits.
func NewRouter(deps RouterDeps) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Recoverer(deps.Logger))
	r.Use(middleware.RequestLogger(deps.Logger))
	r.Use(middleware.CORS(deps.CORSAllowedOrigins))

	loginLimiter := middleware.NewRateLimiter(rate.Limit(5.0/60.0), 10)
	checkoutLimiter := middleware.NewRateLimiter(rate.Limit(10.0/60.0), 10)
	submitLimiter := middleware.NewRateLimiter(rate.Limit(10.0/60.0), 10)

	r.Get("/health", func(w http.ResponseWriter, _ *http.Request) {
		WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	r.Route("/api/v1", func(api chi.Router) {
		// Auth endpoints
		api.Post("/auth/register", deps.AuthHandler.Register)
		api.With(loginLimiter.Middleware).Post("/auth/login", deps.AuthHandler.Login)

		// Payment gateway webhook (authenticated via HMAC signature, not Bearer JWT)
		api.Post("/payments/webhook", deps.PaymentHandler.Webhook)

		// Public / optionally authenticated catalog & preview lesson endpoints
		api.Get("/courses", deps.CourseHandler.ListPublished)
		api.With(middleware.OptionalAuthenticate(deps.JWTSecret)).Get("/courses/{slug}", deps.CourseHandler.GetBySlug)
		api.With(middleware.OptionalAuthenticate(deps.JWTSecret)).Get("/lessons/{lessonId}", deps.LearningHandler.GetLesson)

		// Authenticated routes
		api.Group(func(auth chi.Router) {
			auth.Use(middleware.Authenticate(deps.JWTSecret))

			// Student / enrolled learning & payment confirmation
			auth.With(checkoutLimiter.Middleware).Post("/courses/{courseId}/checkout", deps.PaymentHandler.Checkout)
			auth.Post("/payments/{invoiceCode}/confirm", deps.PaymentHandler.ConfirmManual)
			auth.Post("/lessons/{lessonId}/complete", deps.LearningHandler.CompleteLesson)
			auth.Get("/courses/{courseId}/live-sessions", deps.LiveSessionHandler.ListByCourse)
			auth.Get("/courses/{courseId}/exams", deps.ExamHandler.ListByCourse)
			auth.Post("/exams/{examId}/attempts", deps.ExamHandler.StartAttempt)
			auth.With(submitLimiter.Middleware).Post("/attempts/{attemptId}/submit", deps.ExamHandler.SubmitAttempt)

			// Instructor & Admin content management (ownership verified in service layer)
			auth.Group(func(mgr chi.Router) {
				mgr.Use(middleware.RequireRoles(domain.RoleInstructor, domain.RoleAdmin))
				mgr.Post("/courses", deps.CourseHandler.CreateCourse)
				mgr.Put("/courses/{courseId}", deps.CourseHandler.UpdateCourse)
				mgr.Post("/courses/{courseId}/sections", deps.CourseHandler.CreateSection)
				mgr.Post("/sections/{sectionId}/lessons", deps.CourseHandler.CreateLesson)
				mgr.Post("/courses/{courseId}/live-sessions", deps.LiveSessionHandler.Create)
				mgr.Post("/courses/{courseId}/exams", deps.ExamHandler.CreatePackage)
				mgr.Post("/exams/{examId}/questions", deps.ExamHandler.CreateQuestion)
			})

			// Admin-only routes
			auth.Route("/admin", func(admin chi.Router) {
				admin.Use(middleware.RequireRoles(domain.RoleAdmin))
				admin.Get("/users", deps.AuthHandler.ListUsers)
				admin.Patch("/users/{userId}/role", deps.AuthHandler.UpdateUserRole)
				admin.Get("/payments", deps.PaymentHandler.AdminListPayments)
				admin.Patch("/payments/{paymentId}/verify", deps.PaymentHandler.AdminVerifyPayment)
			})
		})
	})

	return r
}
