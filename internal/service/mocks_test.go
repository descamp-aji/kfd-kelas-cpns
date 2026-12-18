package service_test

import (
	"context"
	"time"

	"github.com/kelas-cpns/api/internal/domain"
)

type mockTxManager struct{}

func (m *mockTxManager) WithTx(ctx context.Context, fn func(txCtx context.Context) error) error {
	return fn(ctx)
}

type mockUserRepo struct {
	users  map[uint64]*domain.User
	nextID uint64
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{users: make(map[uint64]*domain.User), nextID: 1}
}

func (r *mockUserRepo) Create(_ context.Context, u *domain.User) error {
	for _, existing := range r.users {
		if existing.Email == u.Email {
			return domain.NewConflictError("email already registered")
		}
	}
	u.ID = r.nextID
	r.nextID++
	cp := *u
	r.users[u.ID] = &cp
	return nil
}

func (r *mockUserRepo) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	for _, u := range r.users {
		if u.Email == email {
			cp := *u
			return &cp, nil
		}
	}
	return nil, domain.NewNotFoundError("user")
}

func (r *mockUserRepo) GetByID(_ context.Context, id uint64) (*domain.User, error) {
	u, ok := r.users[id]
	if !ok {
		return nil, domain.NewNotFoundError("user")
	}
	cp := *u
	return &cp, nil
}

func (r *mockUserRepo) List(_ context.Context, _, _ int) ([]domain.User, error) {
	out := make([]domain.User, 0, len(r.users))
	for _, u := range r.users {
		out = append(out, *u)
	}
	return out, nil
}

func (r *mockUserRepo) UpdateRole(_ context.Context, id uint64, role domain.Role) error {
	u, ok := r.users[id]
	if !ok {
		return domain.NewNotFoundError("user")
	}
	u.Role = role
	return nil
}

type mockCourseRepo struct {
	courses  map[uint64]*domain.Course
	sections map[uint64]*domain.Section
	lessons  map[uint64]*domain.Lesson
	progress map[[2]uint64]bool
	nextID   uint64
}

func newMockCourseRepo() *mockCourseRepo {
	return &mockCourseRepo{
		courses:  make(map[uint64]*domain.Course),
		sections: make(map[uint64]*domain.Section),
		lessons:  make(map[uint64]*domain.Lesson),
		progress: make(map[[2]uint64]bool),
		nextID:   1,
	}
}

func (r *mockCourseRepo) ListPublished(_ context.Context, _, _ int) ([]domain.Course, error) {
	out := make([]domain.Course, 0)
	for _, c := range r.courses {
		if c.IsPublished {
			out = append(out, *c)
		}
	}
	return out, nil
}

func (r *mockCourseRepo) GetBySlug(_ context.Context, slug string) (*domain.Course, error) {
	for _, c := range r.courses {
		if c.Slug == slug {
			cp := *c
			return &cp, nil
		}
	}
	return nil, domain.NewNotFoundError("course")
}

func (r *mockCourseRepo) GetByID(_ context.Context, id uint64) (*domain.Course, error) {
	c, ok := r.courses[id]
	if !ok {
		return nil, domain.NewNotFoundError("course")
	}
	cp := *c
	return &cp, nil
}

func (r *mockCourseRepo) Create(_ context.Context, c *domain.Course) error {
	c.ID = r.nextID
	r.nextID++
	cp := *c
	r.courses[c.ID] = &cp
	return nil
}

func (r *mockCourseRepo) Update(_ context.Context, c *domain.Course) error {
	if _, ok := r.courses[c.ID]; !ok {
		return domain.NewNotFoundError("course")
	}
	cp := *c
	r.courses[c.ID] = &cp
	return nil
}

func (r *mockCourseRepo) CreateSection(_ context.Context, s *domain.Section) error {
	s.ID = r.nextID
	r.nextID++
	cp := *s
	r.sections[s.ID] = &cp
	return nil
}

func (r *mockCourseRepo) GetSectionByID(_ context.Context, sectionID uint64) (*domain.Section, error) {
	s, ok := r.sections[sectionID]
	if !ok {
		return nil, domain.NewNotFoundError("section")
	}
	cp := *s
	return &cp, nil
}

func (r *mockCourseRepo) ListSectionsWithLessons(_ context.Context, courseID uint64) ([]domain.Section, error) {
	out := make([]domain.Section, 0)
	for _, s := range r.sections {
		if s.CourseID == courseID {
			cp := *s
			for _, l := range r.lessons {
				if l.SectionID == s.ID {
					cp.Lessons = append(cp.Lessons, *l)
				}
			}
			out = append(out, cp)
		}
	}
	return out, nil
}

func (r *mockCourseRepo) CreateLesson(_ context.Context, l *domain.Lesson) error {
	l.ID = r.nextID
	r.nextID++
	cp := *l
	r.lessons[l.ID] = &cp
	return nil
}

func (r *mockCourseRepo) GetLessonByID(_ context.Context, lessonID uint64) (*domain.Lesson, error) {
	l, ok := r.lessons[lessonID]
	if !ok {
		return nil, domain.NewNotFoundError("lesson")
	}
	cp := *l
	return &cp, nil
}

func (r *mockCourseRepo) UpsertLessonProgress(_ context.Context, userID, lessonID uint64) (*domain.LessonProgress, error) {
	r.progress[[2]uint64{userID, lessonID}] = true
	now := time.Now().UTC()
	return &domain.LessonProgress{
		ID:          1,
		UserID:      userID,
		LessonID:    lessonID,
		IsCompleted: true,
		CompletedAt: &now,
	}, nil
}

func (r *mockCourseRepo) CountCourseProgress(_ context.Context, userID, courseID uint64) (int, int, error) {
	total := 0
	completed := 0
	for _, l := range r.lessons {
		if l.CourseID == courseID {
			total++
			if r.progress[[2]uint64{userID, l.ID}] {
				completed++
			}
		}
	}
	return completed, total, nil
}

type mockEnrollmentRepo struct {
	byID   map[uint64]*domain.Enrollment
	nextID uint64
}

func newMockEnrollmentRepo() *mockEnrollmentRepo {
	return &mockEnrollmentRepo{byID: make(map[uint64]*domain.Enrollment), nextID: 1}
}

func (r *mockEnrollmentRepo) GetByUserAndCourse(_ context.Context, userID, courseID uint64) (*domain.Enrollment, error) {
	for _, e := range r.byID {
		if e.UserID == userID && e.CourseID == courseID {
			cp := *e
			return &cp, nil
		}
	}
	return nil, domain.NewNotFoundError("enrollment")
}

func (r *mockEnrollmentRepo) GetByUserAndCourseForUpdate(ctx context.Context, userID, courseID uint64) (*domain.Enrollment, error) {
	return r.GetByUserAndCourse(ctx, userID, courseID)
}

func (r *mockEnrollmentRepo) Create(_ context.Context, e *domain.Enrollment) error {
	e.ID = r.nextID
	r.nextID++
	cp := *e
	r.byID[e.ID] = &cp
	return nil
}

func (r *mockEnrollmentRepo) UpdateStatus(_ context.Context, id uint64, status domain.EnrollmentStatus, setEnrolledAt bool) error {
	e, ok := r.byID[id]
	if !ok {
		return domain.NewNotFoundError("enrollment")
	}
	e.Status = status
	if setEnrolledAt {
		now := time.Now().UTC()
		e.EnrolledAt = &now
	}
	return nil
}

type mockPaymentRepo struct {
	byID   map[uint64]*domain.Payment
	nextID uint64
}

func newMockPaymentRepo() *mockPaymentRepo {
	return &mockPaymentRepo{byID: make(map[uint64]*domain.Payment), nextID: 1}
}

func (r *mockPaymentRepo) Create(_ context.Context, p *domain.Payment) error {
	p.ID = r.nextID
	r.nextID++
	cp := *p
	r.byID[p.ID] = &cp
	return nil
}

func (r *mockPaymentRepo) GetByIDForUpdate(_ context.Context, id uint64) (*domain.Payment, error) {
	p, ok := r.byID[id]
	if !ok {
		return nil, domain.NewNotFoundError("payment")
	}
	cp := *p
	return &cp, nil
}

func (r *mockPaymentRepo) GetByInvoiceCode(_ context.Context, invoiceCode string) (*domain.Payment, error) {
	for _, p := range r.byID {
		if p.InvoiceCode == invoiceCode {
			cp := *p
			return &cp, nil
		}
	}
	return nil, domain.NewNotFoundError("payment")
}

func (r *mockPaymentRepo) GetByInvoiceCodeForUpdate(ctx context.Context, invoiceCode string) (*domain.Payment, error) {
	return r.GetByInvoiceCode(ctx, invoiceCode)
}

func (r *mockPaymentRepo) List(_ context.Context, status *domain.PaymentStatus, _, _ int) ([]domain.Payment, error) {
	out := make([]domain.Payment, 0)
	for _, p := range r.byID {
		if status == nil || p.Status == *status {
			out = append(out, *p)
		}
	}
	return out, nil
}

func (r *mockPaymentRepo) UpdateProofAndStatus(_ context.Context, id uint64, proofURL string, status domain.PaymentStatus) error {
	p, ok := r.byID[id]
	if !ok {
		return domain.NewNotFoundError("payment")
	}
	p.ProofURL = &proofURL
	p.Status = status
	return nil
}

func (r *mockPaymentRepo) UpdateVerification(_ context.Context, id uint64, status domain.PaymentStatus, verifiedBy uint64, setPaidAt bool) error {
	p, ok := r.byID[id]
	if !ok {
		return domain.NewNotFoundError("payment")
	}
	p.Status = status
	p.VerifiedBy = &verifiedBy
	if setPaidAt {
		now := time.Now().UTC()
		p.PaidAt = &now
	}
	return nil
}

func (r *mockPaymentRepo) UpdateGatewayPaid(_ context.Context, id uint64, status domain.PaymentStatus, gatewayRef string, setPaidAt bool) error {
	p, ok := r.byID[id]
	if !ok {
		return domain.NewNotFoundError("payment")
	}
	p.Status = status
	p.GatewayReference = &gatewayRef
	if setPaidAt {
		now := time.Now().UTC()
		p.PaidAt = &now
	}
	return nil
}

type mockLiveSessionRepo struct {
	sessions []domain.LiveSession
	nextID   uint64
}

func newMockLiveSessionRepo() *mockLiveSessionRepo {
	return &mockLiveSessionRepo{nextID: 1}
}

func (r *mockLiveSessionRepo) ListByCourseID(_ context.Context, courseID uint64) ([]domain.LiveSession, error) {
	out := make([]domain.LiveSession, 0)
	for _, s := range r.sessions {
		if s.CourseID == courseID {
			out = append(out, s)
		}
	}
	return out, nil
}

func (r *mockLiveSessionRepo) Create(_ context.Context, s *domain.LiveSession) error {
	s.ID = r.nextID
	r.nextID++
	r.sessions = append(r.sessions, *s)
	return nil
}

type mockExamRepo struct {
	packages  map[uint64]*domain.ExamPackage
	questions map[uint64][]domain.ExamQuestion
	attempts  map[uint64]*domain.ExamAttempt
	answers   map[uint64][]domain.ExamAttemptAnswer
	nextID    uint64
}

func newMockExamRepo() *mockExamRepo {
	return &mockExamRepo{
		packages:  make(map[uint64]*domain.ExamPackage),
		questions: make(map[uint64][]domain.ExamQuestion),
		attempts:  make(map[uint64]*domain.ExamAttempt),
		answers:   make(map[uint64][]domain.ExamAttemptAnswer),
		nextID:    1,
	}
}

func (r *mockExamRepo) ListPackagesByCourseID(_ context.Context, courseID uint64, onlyPublished bool) ([]domain.ExamPackage, error) {
	out := make([]domain.ExamPackage, 0)
	for _, p := range r.packages {
		if p.CourseID == courseID && (!onlyPublished || p.IsPublished) {
			out = append(out, *p)
		}
	}
	return out, nil
}

func (r *mockExamRepo) GetPackageByID(_ context.Context, packageID uint64) (*domain.ExamPackage, error) {
	p, ok := r.packages[packageID]
	if !ok {
		return nil, domain.NewNotFoundError("exam package")
	}
	cp := *p
	return &cp, nil
}

func (r *mockExamRepo) CreatePackage(_ context.Context, pkg *domain.ExamPackage) error {
	pkg.ID = r.nextID
	r.nextID++
	cp := *pkg
	r.packages[pkg.ID] = &cp
	return nil
}

func (r *mockExamRepo) CreateQuestion(_ context.Context, q *domain.ExamQuestion) error {
	q.ID = r.nextID
	r.nextID++
	r.questions[q.ExamPackageID] = append(r.questions[q.ExamPackageID], *q)
	return nil
}

func (r *mockExamRepo) ListQuestionsByPackageID(_ context.Context, packageID uint64) ([]domain.ExamQuestion, error) {
	return append([]domain.ExamQuestion(nil), r.questions[packageID]...), nil
}

func (r *mockExamRepo) CreateAttempt(_ context.Context, a *domain.ExamAttempt) error {
	a.ID = r.nextID
	r.nextID++
	cp := *a
	r.attempts[a.ID] = &cp
	return nil
}

func (r *mockExamRepo) GetAttemptByIDForUpdate(_ context.Context, attemptID uint64) (*domain.ExamAttempt, error) {
	a, ok := r.attempts[attemptID]
	if !ok {
		return nil, domain.NewNotFoundError("exam attempt")
	}
	cp := *a
	return &cp, nil
}

func (r *mockExamRepo) SaveAttemptAnswers(_ context.Context, answers []domain.ExamAttemptAnswer) error {
	if len(answers) > 0 {
		r.answers[answers[0].AttemptID] = append([]domain.ExamAttemptAnswer(nil), answers...)
	}
	return nil
}

func (r *mockExamRepo) CompleteAttempt(_ context.Context, attemptID uint64, totalScore int) error {
	a, ok := r.attempts[attemptID]
	if !ok {
		return domain.NewNotFoundError("exam attempt")
	}
	now := time.Now().UTC()
	a.Status = domain.ExamAttemptSubmitted
	a.SubmittedAt = &now
	a.TotalScore = totalScore
	return nil
}
