package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/kelas-cpns/api/internal/domain"
)

type EnrollmentRepo struct {
	db *sql.DB
}

func NewEnrollmentRepo(db *sql.DB) *EnrollmentRepo {
	return &EnrollmentRepo{db: db}
}

func (r *EnrollmentRepo) GetByUserAndCourse(ctx context.Context, userID, courseID uint64) (*domain.Enrollment, error) {
	const query = `
		SELECT id, user_id, course_id, status, enrolled_at
		FROM enrollments
		WHERE user_id = ? AND course_id = ?`
	return r.scanOne(ctx, query, userID, courseID)
}

func (r *EnrollmentRepo) GetByUserAndCourseForUpdate(ctx context.Context, userID, courseID uint64) (*domain.Enrollment, error) {
	const query = `
		SELECT id, user_id, course_id, status, enrolled_at
		FROM enrollments
		WHERE user_id = ? AND course_id = ?
		FOR UPDATE`
	return r.scanOne(ctx, query, userID, courseID)
}

func (r *EnrollmentRepo) scanOne(ctx context.Context, query string, userID, courseID uint64) (*domain.Enrollment, error) {
	var e domain.Enrollment
	var enrolledAt sql.NullTime
	err := executor(ctx, r.db).QueryRowContext(ctx, query, userID, courseID).Scan(
		&e.ID, &e.UserID, &e.CourseID, &e.Status, &enrolledAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.NewNotFoundError("enrollment")
	}
	if err != nil {
		return nil, fmt.Errorf("get enrollment: %w", err)
	}
	if enrolledAt.Valid {
		e.EnrolledAt = &enrolledAt.Time
	}
	return &e, nil
}

func (r *EnrollmentRepo) Create(ctx context.Context, enrollment *domain.Enrollment) error {
	const query = `
		INSERT INTO enrollments (user_id, course_id, status, enrolled_at)
		VALUES (?, ?, ?, ?)`

	res, err := executor(ctx, r.db).ExecContext(
		ctx, query,
		enrollment.UserID, enrollment.CourseID, enrollment.Status, enrollment.EnrolledAt,
	)
	if err != nil {
		if isDuplicateEntry(err) {
			return domain.NewConflictError("enrollment already exists")
		}
		return fmt.Errorf("create enrollment: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("create enrollment last insert id: %w", err)
	}
	enrollment.ID = uint64(id)
	return nil
}

func (r *EnrollmentRepo) UpdateStatus(ctx context.Context, id uint64, status domain.EnrollmentStatus, setEnrolledAt bool) error {
	var query string
	if setEnrolledAt {
		query = `UPDATE enrollments SET status = ?, enrolled_at = NOW() WHERE id = ?`
	} else {
		query = `UPDATE enrollments SET status = ? WHERE id = ?`
	}

	res, err := executor(ctx, r.db).ExecContext(ctx, query, status, id)
	if err != nil {
		return fmt.Errorf("update enrollment status: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update enrollment status rows affected: %w", err)
	}
	if affected == 0 {
		return domain.NewNotFoundError("enrollment")
	}
	return nil
}
