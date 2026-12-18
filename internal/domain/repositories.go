package domain

import "context"

type TxManager interface {
	WithTx(ctx context.Context, fn func(txCtx context.Context) error) error
}

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByID(ctx context.Context, id uint64) (*User, error)
	List(ctx context.Context, limit, offset int) ([]User, error)
	UpdateRole(ctx context.Context, id uint64, role Role) error
}

type CourseRepository interface {
	ListPublished(ctx context.Context, limit, offset int) ([]Course, error)
	GetBySlug(ctx context.Context, slug string) (*Course, error)
	GetByID(ctx context.Context, id uint64) (*Course, error)
	Create(ctx context.Context, course *Course) error
	Update(ctx context.Context, course *Course) error
	CreateSection(ctx context.Context, section *Section) error
	ListSectionsWithLessons(ctx context.Context, courseID uint64) ([]Section, error)
	GetSectionByID(ctx context.Context, sectionID uint64) (*Section, error)
	CreateLesson(ctx context.Context, lesson *Lesson) error
	GetLessonByID(ctx context.Context, lessonID uint64) (*Lesson, error)
	UpsertLessonProgress(ctx context.Context, userID, lessonID uint64) (*LessonProgress, error)
	CountCourseProgress(ctx context.Context, userID, courseID uint64) (completed int, total int, err error)
}

type EnrollmentRepository interface {
	GetByUserAndCourse(ctx context.Context, userID, courseID uint64) (*Enrollment, error)
	GetByUserAndCourseForUpdate(ctx context.Context, userID, courseID uint64) (*Enrollment, error)
	Create(ctx context.Context, enrollment *Enrollment) error
	UpdateStatus(ctx context.Context, id uint64, status EnrollmentStatus, setEnrolledAt bool) error
}

type PaymentRepository interface {
	Create(ctx context.Context, payment *Payment) error
	GetByIDForUpdate(ctx context.Context, id uint64) (*Payment, error)
	GetByInvoiceCode(ctx context.Context, invoiceCode string) (*Payment, error)
	GetByInvoiceCodeForUpdate(ctx context.Context, invoiceCode string) (*Payment, error)
	List(ctx context.Context, status *PaymentStatus, limit, offset int) ([]Payment, error)
	UpdateProofAndStatus(ctx context.Context, id uint64, proofURL string, status PaymentStatus) error
	UpdateVerification(ctx context.Context, id uint64, status PaymentStatus, verifiedBy uint64, setPaidAt bool) error
	UpdateGatewayPaid(ctx context.Context, id uint64, status PaymentStatus, gatewayRef string, setPaidAt bool) error
}

type LiveSessionRepository interface {
	ListByCourseID(ctx context.Context, courseID uint64) ([]LiveSession, error)
	Create(ctx context.Context, session *LiveSession) error
}

type ExamRepository interface {
	ListPackagesByCourseID(ctx context.Context, courseID uint64, onlyPublished bool) ([]ExamPackage, error)
	GetPackageByID(ctx context.Context, packageID uint64) (*ExamPackage, error)
	CreatePackage(ctx context.Context, pkg *ExamPackage) error
	CreateQuestion(ctx context.Context, q *ExamQuestion) error
	ListQuestionsByPackageID(ctx context.Context, packageID uint64) ([]ExamQuestion, error)
	CreateAttempt(ctx context.Context, attempt *ExamAttempt) error
	GetAttemptByIDForUpdate(ctx context.Context, attemptID uint64) (*ExamAttempt, error)
	SaveAttemptAnswers(ctx context.Context, answers []ExamAttemptAnswer) error
	CompleteAttempt(ctx context.Context, attemptID uint64, totalScore int) error
}
