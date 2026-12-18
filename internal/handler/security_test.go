package handler_test

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kelas-cpns/api/internal/domain"
	"github.com/kelas-cpns/api/internal/handler"
	"github.com/kelas-cpns/api/internal/payment"
	"github.com/kelas-cpns/api/internal/service"
)

type stubTx struct{}

func (s *stubTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }

type memUserRepo struct {
	users  map[uint64]*domain.User
	nextID uint64
}

func (r *memUserRepo) Create(_ context.Context, u *domain.User) error {
	for _, x := range r.users {
		if x.Email == u.Email {
			return domain.NewConflictError("email already registered")
		}
	}
	r.nextID++
	u.ID = r.nextID
	cp := *u
	r.users[u.ID] = &cp
	return nil
}
func (r *memUserRepo) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	for _, x := range r.users {
		if x.Email == email {
			cp := *x
			return &cp, nil
		}
	}
	return nil, domain.NewNotFoundError("user")
}
func (r *memUserRepo) GetByID(_ context.Context, id uint64) (*domain.User, error) {
	x, ok := r.users[id]
	if !ok {
		return nil, domain.NewNotFoundError("user")
	}
	cp := *x
	return &cp, nil
}
func (r *memUserRepo) List(_ context.Context, _, _ int) ([]domain.User, error) {
	out := make([]domain.User, 0, len(r.users))
	for _, x := range r.users {
		out = append(out, *x)
	}
	return out, nil
}
func (r *memUserRepo) UpdateRole(_ context.Context, id uint64, role domain.Role) error {
	x, ok := r.users[id]
	if !ok {
		return domain.NewNotFoundError("user")
	}
	x.Role = role
	return nil
}

type memCourseRepo struct {
	courses  map[uint64]*domain.Course
	sections map[uint64]*domain.Section
	lessons  map[uint64]*domain.Lesson
	nextID   uint64
}

func (r *memCourseRepo) ListPublished(_ context.Context, _, _ int) ([]domain.Course, error) {
	out := make([]domain.Course, 0)
	for _, c := range r.courses {
		if c.IsPublished {
			out = append(out, *c)
		}
	}
	return out, nil
}
func (r *memCourseRepo) GetBySlug(_ context.Context, slug string) (*domain.Course, error) {
	for _, c := range r.courses {
		if c.Slug == slug {
			cp := *c
			return &cp, nil
		}
	}
	return nil, domain.NewNotFoundError("course")
}
func (r *memCourseRepo) GetByID(_ context.Context, id uint64) (*domain.Course, error) {
	c, ok := r.courses[id]
	if !ok {
		return nil, domain.NewNotFoundError("course")
	}
	cp := *c
	return &cp, nil
}
func (r *memCourseRepo) Create(_ context.Context, c *domain.Course) error {
	r.nextID++
	c.ID = r.nextID
	cp := *c
	r.courses[c.ID] = &cp
	return nil
}
func (r *memCourseRepo) Update(_ context.Context, c *domain.Course) error {
	r.courses[c.ID] = c
	return nil
}
func (r *memCourseRepo) CreateSection(_ context.Context, s *domain.Section) error {
	r.nextID++
	s.ID = r.nextID
	cp := *s
	r.sections[s.ID] = &cp
	return nil
}
func (r *memCourseRepo) GetSectionByID(_ context.Context, id uint64) (*domain.Section, error) {
	s, ok := r.sections[id]
	if !ok {
		return nil, domain.NewNotFoundError("section")
	}
	cp := *s
	return &cp, nil
}
func (r *memCourseRepo) ListSectionsWithLessons(_ context.Context, _ uint64) ([]domain.Section, error) {
	return []domain.Section{}, nil
}
func (r *memCourseRepo) CreateLesson(_ context.Context, l *domain.Lesson) error {
	r.nextID++
	l.ID = r.nextID
	cp := *l
	r.lessons[l.ID] = &cp
	return nil
}
func (r *memCourseRepo) GetLessonByID(_ context.Context, id uint64) (*domain.Lesson, error) {
	l, ok := r.lessons[id]
	if !ok {
		return nil, domain.NewNotFoundError("lesson")
	}
	cp := *l
	return &cp, nil
}
func (r *memCourseRepo) UpsertLessonProgress(_ context.Context, userID, lessonID uint64) (*domain.LessonProgress, error) {
	return &domain.LessonProgress{UserID: userID, LessonID: lessonID, IsCompleted: true}, nil
}
func (r *memCourseRepo) CountCourseProgress(_ context.Context, _, _ uint64) (int, int, error) {
	return 1, 1, nil
}

type memEnrollmentRepo struct {
	items  map[uint64]*domain.Enrollment
	nextID uint64
}

func (r *memEnrollmentRepo) GetByUserAndCourse(_ context.Context, userID, courseID uint64) (*domain.Enrollment, error) {
	for _, e := range r.items {
		if e.UserID == userID && e.CourseID == courseID {
			cp := *e
			return &cp, nil
		}
	}
	return nil, domain.NewNotFoundError("enrollment")
}
func (r *memEnrollmentRepo) GetByUserAndCourseForUpdate(ctx context.Context, u, c uint64) (*domain.Enrollment, error) {
	return r.GetByUserAndCourse(ctx, u, c)
}
func (r *memEnrollmentRepo) Create(_ context.Context, e *domain.Enrollment) error {
	r.nextID++
	e.ID = r.nextID
	cp := *e
	r.items[e.ID] = &cp
	return nil
}
func (r *memEnrollmentRepo) UpdateStatus(_ context.Context, id uint64, status domain.EnrollmentStatus, _ bool) error {
	e, ok := r.items[id]
	if !ok {
		return domain.NewNotFoundError("enrollment")
	}
	e.Status = status
	return nil
}

type memPaymentRepo struct {
	items  map[uint64]*domain.Payment
	nextID uint64
}

func (r *memPaymentRepo) Create(_ context.Context, p *domain.Payment) error {
	r.nextID++
	p.ID = r.nextID
	cp := *p
	r.items[p.ID] = &cp
	return nil
}
func (r *memPaymentRepo) GetByIDForUpdate(_ context.Context, id uint64) (*domain.Payment, error) {
	p, ok := r.items[id]
	if !ok {
		return nil, domain.NewNotFoundError("payment")
	}
	cp := *p
	return &cp, nil
}
func (r *memPaymentRepo) GetByInvoiceCode(_ context.Context, code string) (*domain.Payment, error) {
	for _, p := range r.items {
		if p.InvoiceCode == code {
			cp := *p
			return &cp, nil
		}
	}
	return nil, domain.NewNotFoundError("payment")
}
func (r *memPaymentRepo) GetByInvoiceCodeForUpdate(ctx context.Context, code string) (*domain.Payment, error) {
	return r.GetByInvoiceCode(ctx, code)
}
func (r *memPaymentRepo) List(_ context.Context, _ *domain.PaymentStatus, _, _ int) ([]domain.Payment, error) {
	return []domain.Payment{}, nil
}
func (r *memPaymentRepo) UpdateProofAndStatus(_ context.Context, id uint64, proofURL string, st domain.PaymentStatus) error {
	r.items[id].ProofURL = &proofURL
	r.items[id].Status = st
	return nil
}
func (r *memPaymentRepo) UpdateVerification(_ context.Context, id uint64, st domain.PaymentStatus, by uint64, _ bool) error {
	r.items[id].Status = st
	r.items[id].VerifiedBy = &by
	return nil
}
func (r *memPaymentRepo) UpdateGatewayPaid(_ context.Context, id uint64, st domain.PaymentStatus, ref string, _ bool) error {
	r.items[id].Status = st
	r.items[id].GatewayReference = &ref
	return nil
}

type memLiveRepo struct{}

func (r *memLiveRepo) ListByCourseID(_ context.Context, _ uint64) ([]domain.LiveSession, error) {
	return []domain.LiveSession{}, nil
}
func (r *memLiveRepo) Create(_ context.Context, _ *domain.LiveSession) error { return nil }

type memExamRepo struct {
	pkgs      map[uint64]*domain.ExamPackage
	questions map[uint64][]domain.ExamQuestion
	attempts  map[uint64]*domain.ExamAttempt
	nextID    uint64
}

func (r *memExamRepo) ListPackagesByCourseID(_ context.Context, _ uint64, _ bool) ([]domain.ExamPackage, error) {
	return []domain.ExamPackage{}, nil
}
func (r *memExamRepo) GetPackageByID(_ context.Context, id uint64) (*domain.ExamPackage, error) {
	p, ok := r.pkgs[id]
	if !ok {
		return nil, domain.NewNotFoundError("exam package")
	}
	return p, nil
}
func (r *memExamRepo) CreatePackage(_ context.Context, p *domain.ExamPackage) error {
	r.nextID++
	p.ID = r.nextID
	r.pkgs[p.ID] = p
	return nil
}
func (r *memExamRepo) CreateQuestion(_ context.Context, q *domain.ExamQuestion) error {
	r.nextID++
	q.ID = r.nextID
	r.questions[q.ExamPackageID] = append(r.questions[q.ExamPackageID], *q)
	return nil
}
func (r *memExamRepo) ListQuestionsByPackageID(_ context.Context, id uint64) ([]domain.ExamQuestion, error) {
	return r.questions[id], nil
}
func (r *memExamRepo) CreateAttempt(_ context.Context, a *domain.ExamAttempt) error {
	r.nextID++
	a.ID = r.nextID
	cp := *a
	r.attempts[a.ID] = &cp
	return nil
}
func (r *memExamRepo) GetAttemptByIDForUpdate(_ context.Context, id uint64) (*domain.ExamAttempt, error) {
	a, ok := r.attempts[id]
	if !ok {
		return nil, domain.NewNotFoundError("exam attempt")
	}
	cp := *a
	return &cp, nil
}
func (r *memExamRepo) SaveAttemptAnswers(_ context.Context, _ []domain.ExamAttemptAnswer) error { return nil }
func (r *memExamRepo) CompleteAttempt(_ context.Context, id uint64, score int) error {
	r.attempts[id].Status = domain.ExamAttemptSubmitted
	r.attempts[id].TotalScore = score
	return nil
}

func TestHTTPAuthRBACAndSecurityHardening(t *testing.T) {
	const jwtSecret = "test-jwt-secret-must-be-long-enough"
	const webhookSecret = "test-webhook-secret"

	userRepo := &memUserRepo{users: make(map[uint64]*domain.User)}
	courseRepo := &memCourseRepo{
		courses:  map[uint64]*domain.Course{1: {ID: 1, InstructorID: 99, Title: "CPNS", Slug: "cpns", Description: "Desc", Price: 100000, IsPublished: true}},
		sections: make(map[uint64]*domain.Section),
		lessons:  make(map[uint64]*domain.Lesson),
	}
	enrollRepo := &memEnrollmentRepo{items: make(map[uint64]*domain.Enrollment)}
	payRepo := &memPaymentRepo{items: make(map[uint64]*domain.Payment)}
	examRepo := &memExamRepo{
		pkgs: map[uint64]*domain.ExamPackage{
			1: {ID: 1, CourseID: 1, Title: "Simulasi 1", ExamType: domain.ExamTypeTryout, DurationMinutes: 60, IsPublished: true},
		},
		questions: map[uint64][]domain.ExamQuestion{
			1: {{
				ID:            1,
				ExamPackageID: 1,
				CategoryCode:  domain.ExamCategoryTWK,
				QuestionText:  "Ibu kota NKRI saat proklamasi?",
				OptionsJSON:   json.RawMessage(`[{"key":"A","text":"Jakarta"},{"key":"B","text":"Bandung"}]`),
				CorrectOption: "A",
				SortOrder:     1,
			}},
		},
		attempts: make(map[uint64]*domain.ExamAttempt),
	}

	tx := &stubTx{}
	gw := payment.NewManualTransferGateway(webhookSecret)
	authSvc := service.NewAuthService(userRepo, jwtSecret, time.Hour)
	courseSvc := service.NewCourseService(courseRepo)
	learningSvc := service.NewLearningService(courseRepo, enrollRepo)
	paymentSvc := service.NewPaymentService(tx, courseRepo, enrollRepo, payRepo, gw)
	liveSvc := service.NewLiveSessionService(courseRepo, enrollRepo, &memLiveRepo{})
	examSvc := service.NewExamService(tx, courseRepo, enrollRepo, examRepo)

	router := handler.NewRouter(handler.RouterDeps{
		Logger:             slog.New(slog.NewTextHandler(io.Discard, nil)),
		JWTSecret:          jwtSecret,
		CORSAllowedOrigins: []string{"http://localhost:5173"},
		AuthHandler:        handler.NewAuthHandler(authSvc),
		CourseHandler:      handler.NewCourseHandler(courseSvc),
		LearningHandler:    handler.NewLearningHandler(learningSvc),
		PaymentHandler:     handler.NewPaymentHandler(paymentSvc),
		LiveSessionHandler: handler.NewLiveSessionHandler(liveSvc),
		ExamHandler:        handler.NewExamHandler(examSvc),
	})

	// 1. Register student: status 201 and password_hash must NOT leak in JSON.
	regBody := `{"name":"Budi Santoso","email":"budi@example.com","password":"Password123!"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(regBody))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on register, got %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "password_hash") {
		t.Fatalf("password_hash leaked in register response")
	}

	var regResp struct {
		Data domain.AuthResponse `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &regResp)
	studentToken := regResp.Data.AccessToken

	// 2. Invalid token -> 401 Unauthorized.
	req = httptest.NewRequest(http.MethodGet, "/api/v1/admin/users", nil)
	req.Header.Set("Authorization", "Bearer invalid.jwt.token")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid token, got %d", rec.Code)
	}

	// 3. RBAC: student accessing admin & instructor endpoints -> 403 Forbidden.
	for _, tc := range []struct {
		method string
		path   string
		body   string
	}{
		{http.MethodGet, "/api/v1/admin/users", ""},
		{http.MethodPatch, "/api/v1/admin/payments/1/verify", `{"approve":true}`},
		{http.MethodPost, "/api/v1/courses", `{"title":"Hack","slug":"hack","description":"d","price":0}`},
		{http.MethodPost, "/api/v1/courses/1/live-sessions", `{"title":"Hack Live"}`},
	} {
		req = httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.Header.Set("Authorization", "Bearer "+studentToken)
		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for student on %s %s, got %d", tc.method, tc.path, rec.Code)
		}
	}

	// 4. Validation error on invalid register input -> 422 Unprocessable Entity.
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"name":"A","email":"bad","password":"123"}`))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422 for invalid register payload, got %d", rec.Code)
	}

	// 5. Checkout -> webhook with bad signature (401) -> valid signature (200) -> start attempt (201, no answer leak).
	req = httptest.NewRequest(http.MethodPost, "/api/v1/courses/1/checkout", nil)
	req.Header.Set("Authorization", "Bearer "+studentToken)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on checkout, got %d: %s", rec.Code, rec.Body.String())
	}
	var checkoutResp struct {
		Data domain.CheckoutResponse `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &checkoutResp)

	webhookPayload, _ := json.Marshal(domain.PaymentWebhookPayload{
		InvoiceCode:      checkoutResp.Data.Payment.InvoiceCode,
		GatewayReference: "GW-123",
		Status:           domain.PaymentStatusPaid,
		Amount:           100000,
	})

	req = httptest.NewRequest(http.MethodPost, "/api/v1/payments/webhook", bytes.NewReader(webhookPayload))
	req.Header.Set("X-Webhook-Signature", "tampered")
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on invalid webhook signature, got %d", rec.Code)
	}

	mac := hmac.New(sha256.New, []byte(webhookSecret))
	mac.Write(webhookPayload)
	sig := hex.EncodeToString(mac.Sum(nil))

	req = httptest.NewRequest(http.MethodPost, "/api/v1/payments/webhook", bytes.NewReader(webhookPayload))
	req.Header.Set("X-Webhook-Signature", sig)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid webhook, got %d: %s", rec.Code, rec.Body.String())
	}

	// Start exam attempt now that enrollment is active via webhook.
	req = httptest.NewRequest(http.MethodPost, "/api/v1/exams/1/attempts", nil)
	req.Header.Set("Authorization", "Bearer "+studentToken)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on start attempt, got %d: %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "correct_option") || strings.Contains(rec.Body.String(), "explanation") {
		t.Fatalf("exam attempt leaked answer key or explanation: %s", rec.Body.String())
	}
}
