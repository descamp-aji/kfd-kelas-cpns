package service

import (
	"context"
	"errors"
	"strings"

	"github.com/kelas-cpns/api/internal/domain"
)

type LiveSessionService struct {
	courses     domain.CourseRepository
	enrollments domain.EnrollmentRepository
	sessions    domain.LiveSessionRepository
}

func NewLiveSessionService(
	courses domain.CourseRepository,
	enrollments domain.EnrollmentRepository,
	sessions domain.LiveSessionRepository,
) *LiveSessionService {
	return &LiveSessionService{
		courses:     courses,
		enrollments: enrollments,
		sessions:    sessions,
	}
}

func (s *LiveSessionService) ListByCourse(ctx context.Context, actor domain.AuthClaims, courseID uint64) ([]domain.LiveSession, error) {
	course, err := s.courses.GetByID(ctx, courseID)
	if err != nil {
		return nil, err
	}

	if !canManageCourse(actor, course) {
		enr, err := s.enrollments.GetByUserAndCourse(ctx, actor.UserID, courseID)
		if err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return nil, domain.NewForbiddenError("active enrollment is required to view live sessions")
			}
			return nil, err
		}
		if enr.Status != domain.EnrollmentStatusActive {
			return nil, domain.NewForbiddenError("enrollment is not active")
		}
	}

	return s.sessions.ListByCourseID(ctx, courseID)
}

func (s *LiveSessionService) Create(ctx context.Context, actor domain.AuthClaims, courseID uint64, req domain.CreateLiveSessionRequest) (*domain.LiveSession, error) {
	course, err := s.courses.GetByID(ctx, courseID)
	if err != nil {
		return nil, err
	}

	if !canManageCourse(actor, course) {
		return nil, domain.NewForbiddenError("only course instructor or admin can create live sessions")
	}

	title := strings.TrimSpace(req.Title)
	if len(title) < 3 || len(title) > 200 {
		return nil, domain.NewValidationError("title must be between 3 and 200 characters")
	}
	if req.ScheduledStart.IsZero() || req.ScheduledEnd.IsZero() || !req.ScheduledEnd.After(req.ScheduledStart) {
		return nil, domain.NewValidationError("scheduled_end must be after scheduled_start")
	}

	session := &domain.LiveSession{
		CourseID:       courseID,
		InstructorID:   course.InstructorID,
		Title:          title,
		ScheduledStart: req.ScheduledStart.UTC(),
		ScheduledEnd:   req.ScheduledEnd.UTC(),
		MeetingURL:     req.MeetingURL,
		RecordingURL:   req.RecordingURL,
		Status:         domain.LiveSessionStatusScheduled,
	}
	if err := s.sessions.Create(ctx, session); err != nil {
		return nil, err
	}
	return session, nil
}
