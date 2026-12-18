package service_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/kelas-cpns/api/internal/domain"
	"github.com/kelas-cpns/api/internal/payment"
	"github.com/kelas-cpns/api/internal/service"
)

func TestPaymentCheckoutFreeAndPaidFlows(t *testing.T) {
	ctx := context.Background()
	courseRepo := newMockCourseRepo()
	enrollRepo := newMockEnrollmentRepo()
	payRepo := newMockPaymentRepo()
	gw := payment.NewManualTransferGateway("super-secret-webhook")
	svc := service.NewPaymentService(&mockTxManager{}, courseRepo, enrollRepo, payRepo, gw)

	freeCourse := &domain.Course{InstructorID: 10, Title: "Pengantar CPNS Gratis", Slug: "gratis", Description: "Gratis", Price: 0, IsPublished: true}
	paidCourse := &domain.Course{InstructorID: 10, Title: "Bimbel SKD Intensif", Slug: "skd-intensif", Description: "Berbayar", Price: 250000, IsPublished: true}
	_ = courseRepo.Create(ctx, freeCourse)
	_ = courseRepo.Create(ctx, paidCourse)

	studentA := domain.AuthClaims{UserID: 101, Role: domain.RoleStudent}
	studentB := domain.AuthClaims{UserID: 102, Role: domain.RoleStudent}
	admin := domain.AuthClaims{UserID: 1, Role: domain.RoleAdmin}

	// 1. Free checkout -> immediately active without payment record.
	freeRes, err := svc.Checkout(ctx, studentA, freeCourse.ID, domain.CheckoutRequest{})
	if err != nil {
		t.Fatalf("expected free checkout success, got %v", err)
	}
	if freeRes.Enrollment.Status != domain.EnrollmentStatusActive {
		t.Fatalf("expected active enrollment for free course, got %s", freeRes.Enrollment.Status)
	}
	if freeRes.Payment != nil {
		t.Fatalf("expected nil payment for free course")
	}

	// 2. Paid checkout -> pending enrollment + pending invoice.
	paidRes, err := svc.Checkout(ctx, studentA, paidCourse.ID, domain.CheckoutRequest{})
	if err != nil {
		t.Fatalf("expected paid checkout success, got %v", err)
	}
	if paidRes.Enrollment.Status != domain.EnrollmentStatusPending {
		t.Fatalf("expected pending enrollment, got %s", paidRes.Enrollment.Status)
	}
	if paidRes.Payment == nil || paidRes.Payment.Status != domain.PaymentStatusPending || paidRes.Payment.InvoiceCode == "" {
		t.Fatalf("expected pending payment with invoice code, got %+v", paidRes.Payment)
	}

	// 3. IDOR check: student B cannot confirm student A's invoice.
	_, err = svc.ConfirmManualPayment(ctx, studentB, paidRes.Payment.InvoiceCode, domain.ConfirmPaymentRequest{
		ProofURL: "https://example.com/proof-b.jpg",
	})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected ErrForbidden when student B confirms student A invoice, got %v", err)
	}

	// 4. Student A confirms own invoice -> waiting_verification.
	confirmed, err := svc.ConfirmManualPayment(ctx, studentA, paidRes.Payment.InvoiceCode, domain.ConfirmPaymentRequest{
		ProofURL: "https://example.com/proof-a.jpg",
	})
	if err != nil {
		t.Fatalf("expected confirm success, got %v", err)
	}
	if confirmed.Status != domain.PaymentStatusWaitingVerification {
		t.Fatalf("expected waiting_verification, got %s", confirmed.Status)
	}

	// 5. Non-admin cannot verify payment.
	_, err = svc.VerifyPayment(ctx, studentA, confirmed.ID, domain.VerifyPaymentRequest{Approve: true})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for student verify, got %v", err)
	}

	// 6. Admin verifies -> payment paid & enrollment active atomically.
	verified, err := svc.VerifyPayment(ctx, admin, confirmed.ID, domain.VerifyPaymentRequest{Approve: true})
	if err != nil {
		t.Fatalf("expected admin verify success, got %v", err)
	}
	if verified.Status != domain.PaymentStatusPaid || verified.VerifiedBy == nil || *verified.VerifiedBy != admin.UserID {
		t.Fatalf("expected paid status with verified_by=%d, got %+v", admin.UserID, verified)
	}
	enr, err := enrollRepo.GetByUserAndCourse(ctx, studentA.UserID, paidCourse.ID)
	if err != nil || enr.Status != domain.EnrollmentStatusActive {
		t.Fatalf("expected enrollment to become active, got %+v, err=%v", enr, err)
	}
}

func TestPaymentWebhookSignatureAndIdempotency(t *testing.T) {
	ctx := context.Background()
	const secret = "webhook-secret-key"

	courseRepo := newMockCourseRepo()
	enrollRepo := newMockEnrollmentRepo()
	payRepo := newMockPaymentRepo()
	gw := payment.NewManualTransferGateway(secret)
	svc := service.NewPaymentService(&mockTxManager{}, courseRepo, enrollRepo, payRepo, gw)

	course := &domain.Course{InstructorID: 10, Title: "Tryout Akbar", Slug: "tryout-akbar", Description: "Desc", Price: 150000, IsPublished: true}
	_ = courseRepo.Create(ctx, course)

	student := domain.AuthClaims{UserID: 201, Role: domain.RoleStudent}
	checkoutRes, err := svc.Checkout(ctx, student, course.ID, domain.CheckoutRequest{})
	if err != nil {
		t.Fatalf("checkout failed: %v", err)
	}

	payload, _ := json.Marshal(domain.PaymentWebhookPayload{
		InvoiceCode:      checkoutRes.Payment.InvoiceCode,
		GatewayReference: "MIDTRANS-998877",
		Status:           domain.PaymentStatusPaid,
		Amount:           150000,
	})

	// Invalid signature must fail with ErrUnauthorized.
	if _, err := svc.HandleWebhook(ctx, payload, "invalid-signature"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for invalid signature, got %v", err)
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	validSig := hex.EncodeToString(mac.Sum(nil))

	// First valid webhook activates enrollment.
	first, err := svc.HandleWebhook(ctx, payload, validSig)
	if err != nil {
		t.Fatalf("expected valid webhook success, got %v", err)
	}
	if first.Status != domain.PaymentStatusPaid {
		t.Fatalf("expected paid status, got %s", first.Status)
	}
	enr, _ := enrollRepo.GetByUserAndCourse(ctx, student.UserID, course.ID)
	if enr.Status != domain.EnrollmentStatusActive {
		t.Fatalf("expected active enrollment after webhook, got %s", enr.Status)
	}

	// Duplicate webhook must be idempotent (succeed without error).
	second, err := svc.HandleWebhook(ctx, payload, validSig)
	if err != nil {
		t.Fatalf("expected idempotent webhook success, got %v", err)
	}
	if second.Status != domain.PaymentStatusPaid {
		t.Fatalf("expected paid status on duplicate webhook, got %s", second.Status)
	}
}

func TestLearningAccessControlAndProgressCalculation(t *testing.T) {
	ctx := context.Background()
	courseRepo := newMockCourseRepo()
	enrollRepo := newMockEnrollmentRepo()
	svc := service.NewLearningService(courseRepo, enrollRepo)

	course := &domain.Course{InstructorID: 10, Title: "TWK Dasar", Slug: "twk-dasar", Description: "Desc", Price: 100000, IsPublished: true}
	_ = courseRepo.Create(ctx, course)

	sec := &domain.Section{CourseID: course.ID, Title: "Bab 1", SortOrder: 1}
	_ = courseRepo.CreateSection(ctx, sec)

	previewLesson := &domain.Lesson{SectionID: sec.ID, CourseID: course.ID, Title: "Preview", ContentType: domain.ContentTypeArticle, IsPreview: true}
	private1 := &domain.Lesson{SectionID: sec.ID, CourseID: course.ID, Title: "Private 1", ContentType: domain.ContentTypeVideo, IsPreview: false}
	private2 := &domain.Lesson{SectionID: sec.ID, CourseID: course.ID, Title: "Private 2", ContentType: domain.ContentTypeArticle, IsPreview: false}
	private3 := &domain.Lesson{SectionID: sec.ID, CourseID: course.ID, Title: "Private 3", ContentType: domain.ContentTypeArticle, IsPreview: false}
	_ = courseRepo.CreateLesson(ctx, previewLesson)
	_ = courseRepo.CreateLesson(ctx, private1)
	_ = courseRepo.CreateLesson(ctx, private2)
	_ = courseRepo.CreateLesson(ctx, private3)

	// Preview is accessible even without login.
	if _, err := svc.GetLesson(ctx, nil, previewLesson.ID); err != nil {
		t.Fatalf("expected preview lesson accessible publicly, got %v", err)
	}

	// Student with pending enrollment cannot access non-preview lesson.
	pendingStudent := domain.AuthClaims{UserID: 301, Role: domain.RoleStudent}
	_ = enrollRepo.Create(ctx, &domain.Enrollment{UserID: pendingStudent.UserID, CourseID: course.ID, Status: domain.EnrollmentStatusPending})
	if _, err := svc.GetLesson(ctx, &pendingStudent, private1.ID); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for pending enrollment, got %v", err)
	}

	// Student with expired enrollment cannot access non-preview lesson.
	expiredStudent := domain.AuthClaims{UserID: 302, Role: domain.RoleStudent}
	_ = enrollRepo.Create(ctx, &domain.Enrollment{UserID: expiredStudent.UserID, CourseID: course.ID, Status: domain.EnrollmentStatusExpired})
	if _, err := svc.GetLesson(ctx, &expiredStudent, private1.ID); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for expired enrollment, got %v", err)
	}

	// Active student accesses lesson and completes 1 of 4 lessons -> 25%.
	activeStudent := domain.AuthClaims{UserID: 303, Role: domain.RoleStudent}
	_ = enrollRepo.Create(ctx, &domain.Enrollment{UserID: activeStudent.UserID, CourseID: course.ID, Status: domain.EnrollmentStatusActive})
	if _, err := svc.GetLesson(ctx, &activeStudent, private1.ID); err != nil {
		t.Fatalf("expected active student to read private lesson, got %v", err)
	}

	prog, err := svc.CompleteLesson(ctx, activeStudent, private1.ID)
	if err != nil {
		t.Fatalf("complete lesson failed: %v", err)
	}
	if prog.CompletedLessons != 1 || prog.TotalLessons != 4 || prog.ProgressPercent != 25 {
		t.Fatalf("expected 1/4 (25%%), got %d/%d (%.2f%%)", prog.CompletedLessons, prog.TotalLessons, prog.ProgressPercent)
	}
}

func TestInstructorOwnershipIsolation(t *testing.T) {
	ctx := context.Background()
	courseRepo := newMockCourseRepo()
	enrollRepo := newMockEnrollmentRepo()
	liveRepo := newMockLiveSessionRepo()

	courseSvc := service.NewCourseService(courseRepo)
	liveSvc := service.NewLiveSessionService(courseRepo, enrollRepo, liveRepo)

	instructorA := domain.AuthClaims{UserID: 501, Role: domain.RoleInstructor}
	instructorB := domain.AuthClaims{UserID: 502, Role: domain.RoleInstructor}

	courseA, err := courseSvc.CreateCourse(ctx, instructorA, domain.CreateCourseRequest{
		Title:       "Kelas Milik A",
		Slug:        "kelas-milik-a",
		Description: "Deskripsi",
		Price:       100000,
		IsPublished: true,
	})
	if err != nil {
		t.Fatalf("instructor A create course failed: %v", err)
	}

	// Instructor B cannot update Instructor A's course.
	_, err = courseSvc.UpdateCourse(ctx, instructorB, courseA.ID, domain.UpdateCourseRequest{
		Title:       "Dibajak B",
		Description: "Desc",
	})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected ErrForbidden when instructor B edits instructor A course, got %v", err)
	}

	// Instructor B cannot create live session on Instructor A's course.
	_, err = liveSvc.Create(ctx, instructorB, courseA.ID, domain.CreateLiveSessionRequest{
		Title:          "Live Ilegal",
		ScheduledStart: time.Now().Add(time.Hour),
		ScheduledEnd:   time.Now().Add(2 * time.Hour),
	})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected ErrForbidden when instructor B creates live session on instructor A course, got %v", err)
	}
}

func TestExamScoringSanitizationAndAttemptOwnership(t *testing.T) {
	ctx := context.Background()
	courseRepo := newMockCourseRepo()
	enrollRepo := newMockEnrollmentRepo()
	examRepo := newMockExamRepo()
	svc := service.NewExamService(&mockTxManager{}, courseRepo, enrollRepo, examRepo)

	instructor := domain.AuthClaims{UserID: 10, Role: domain.RoleInstructor}
	studentA := domain.AuthClaims{UserID: 601, Role: domain.RoleStudent}
	studentB := domain.AuthClaims{UserID: 602, Role: domain.RoleStudent}

	course := &domain.Course{InstructorID: instructor.UserID, Title: "Tryout SKD", Slug: "tryout-skd", Description: "Desc", Price: 100000, IsPublished: true}
	_ = courseRepo.Create(ctx, course)
	_ = enrollRepo.Create(ctx, &domain.Enrollment{UserID: studentA.UserID, CourseID: course.ID, Status: domain.EnrollmentStatusActive})
	_ = enrollRepo.Create(ctx, &domain.Enrollment{UserID: studentB.UserID, CourseID: course.ID, Status: domain.EnrollmentStatusPending})

	pkg, err := svc.CreatePackage(ctx, instructor, course.ID, domain.CreateExamPackageRequest{
		Title:           "Tryout SKD 1",
		ExamType:        domain.ExamTypeTryout,
		DurationMinutes: 100,
		IsPublished:     true,
	})
	if err != nil {
		t.Fatalf("create package failed: %v", err)
	}

	expTWK := "Pasal 1 ayat 1 UUD 1945"
	qTWK, _ := svc.CreateQuestion(ctx, instructor, pkg.ID, domain.CreateExamQuestionRequest{
		CategoryCode:  domain.ExamCategoryTWK,
		QuestionText:  "Bentuk negara Indonesia adalah...",
		Options:       []domain.ExamOption{{Key: "A", Text: "Kesatuan"}, {Key: "B", Text: "Serikat"}},
		CorrectOption: "A",
		Explanation:   &expTWK,
		SortOrder:     1,
	})
	expTIU := "2 + 2 = 4"
	qTIU, _ := svc.CreateQuestion(ctx, instructor, pkg.ID, domain.CreateExamQuestionRequest{
		CategoryCode:  domain.ExamCategoryTIU,
		QuestionText:  "Hasil 2 + 2 adalah...",
		Options:       []domain.ExamOption{{Key: "A", Text: "3"}, {Key: "B", Text: "4"}},
		CorrectOption: "B",
		Explanation:   &expTIU,
		SortOrder:     2,
	})
	expTKP := "Utamakan pelayanan publik"
	qTKP, _ := svc.CreateQuestion(ctx, instructor, pkg.ID, domain.CreateExamQuestionRequest{
		CategoryCode:  domain.ExamCategoryTKP,
		QuestionText:  "Saat antrean panjang di loket pelayanan...",
		Options:       []domain.ExamOption{{Key: "A", Text: "Melayani dengan sigap", Score: 5}, {Key: "B", Text: "Menunda layanan", Score: 1}, {Key: "C", Text: "Meminta bantuan rekan", Score: 4}},
		CorrectOption: "A",
		Explanation:   &expTKP,
		SortOrder:     3,
	})

	// Student B with pending enrollment cannot start attempt.
	if _, err := svc.StartAttempt(ctx, studentB, pkg.ID); !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for pending student starting attempt, got %v", err)
	}

	// Student A starts attempt; ensure sanitized JSON has no answer keys/explanations.
	started, err := svc.StartAttempt(ctx, studentA, pkg.ID)
	if err != nil {
		t.Fatalf("start attempt failed: %v", err)
	}
	rawStartJSON, _ := json.Marshal(started)
	for _, forbiddenField := range []string{"correct_option", "explanation", expTWK, expTKP} {
		if containsString(string(rawStartJSON), forbiddenField) {
			t.Fatalf("start attempt response leaked %q", forbiddenField)
		}
	}

	// IDOR check: Student B cannot submit Student A's attempt.
	_, err = svc.SubmitAttempt(ctx, studentB, started.Attempt.ID, domain.SubmitAttemptRequest{})
	if !errors.Is(err, domain.ErrForbidden) {
		t.Fatalf("expected ErrForbidden when student B submits student A attempt, got %v", err)
	}

	// Student A submits: TWK right (+5), TIU wrong (0), TKP option C (+4) => total 9.
	submitted, err := svc.SubmitAttempt(ctx, studentA, started.Attempt.ID, domain.SubmitAttemptRequest{
		Answers: []domain.SubmitAnswerInput{
			{QuestionID: qTWK.ID, SelectedOption: "A"},
			{QuestionID: qTIU.ID, SelectedOption: "A"},
			{QuestionID: qTKP.ID, SelectedOption: "C"},
		},
	})
	if err != nil {
		t.Fatalf("submit attempt failed: %v", err)
	}
	if submitted.TotalScore != 9 {
		t.Fatalf("expected total score 9 (TWK 5 + TIU 0 + TKP 4), got %d", submitted.TotalScore)
	}
	if len(submitted.CategoryScores) != 3 {
		t.Fatalf("expected 3 category summaries, got %d", len(submitted.CategoryScores))
	}
	if len(submitted.Reviews) != 3 || submitted.Reviews[0].Explanation == nil {
		t.Fatalf("expected reviews with explanations after submit")
	}

	// Double submit must fail with ErrConflict.
	if _, err := svc.SubmitAttempt(ctx, studentA, started.Attempt.ID, domain.SubmitAttemptRequest{}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("expected ErrConflict on double submit, got %v", err)
	}
}

func containsString(haystack, needle string) bool {
	return len(needle) > 0 && len(haystack) >= len(needle) && (func() bool {
		for i := 0; i <= len(haystack)-len(needle); i++ {
			if haystack[i:i+len(needle)] == needle {
				return true
			}
		}
		return false
	})()
}
