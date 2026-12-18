package service

import (
	"context"
	"errors"
	"math"

	"github.com/kelas-cpns/api/internal/domain"
)

type LearningService struct {
	courses     domain.CourseRepository
	enrollments domain.EnrollmentRepository
}

func NewLearningService(courses domain.CourseRepository, enrollments domain.EnrollmentRepository) *LearningService {
	return &LearningService{
		courses:     courses,
		enrollments: enrollments,
	}
}

// GetLesson enforces preview or active enrollment access control before returning private content.
func (s *LearningService) GetLesson(ctx context.Context, actor *domain.AuthClaims, lessonID uint64) (*domain.Lesson, error) {
	lesson, err := s.courses.GetLessonByID(ctx, lessonID)
	if err != nil {
		return nil, err
	}

	if lesson.IsPreview {
		return lesson, nil
	}

	if actor == nil {
		return nil, domain.NewUnauthorizedError("authentication required to access this lesson")
	}

	if err := s.ensureCourseAccess(ctx, *actor, lesson.CourseID); err != nil {
		return nil, err
	}
	return lesson, nil
}

// CompleteLesson marks a lesson completed and returns updated course progress percentage.
func (s *LearningService) CompleteLesson(ctx context.Context, actor domain.AuthClaims, lessonID uint64) (*domain.LessonCompletionResponse, error) {
	lesson, err := s.courses.GetLessonByID(ctx, lessonID)
	if err != nil {
		return nil, err
	}

	if err := s.ensureCourseAccess(ctx, actor, lesson.CourseID); err != nil {
		return nil, err
	}

	progress, err := s.courses.UpsertLessonProgress(ctx, actor.UserID, lessonID)
	if err != nil {
		return nil, err
	}

	completed, total, err := s.courses.CountCourseProgress(ctx, actor.UserID, lesson.CourseID)
	if err != nil {
		return nil, err
	}

	pct := 0.0
	if total > 0 {
		pct = math.Round((float64(completed)/float64(total))*10000) / 100
	}

	return &domain.LessonCompletionResponse{
		LessonID:         lesson.ID,
		CourseID:         lesson.CourseID,
		IsCompleted:      progress.IsCompleted,
		CompletedAt:      progress.CompletedAt,
		CompletedLessons: completed,
		TotalLessons:     total,
		ProgressPercent:  pct,
	}, nil
}

func (s *LearningService) ensureCourseAccess(ctx context.Context, actor domain.AuthClaims, courseID uint64) error {
	if actor.Role == domain.RoleAdmin {
		return nil
	}
	course, err := s.courses.GetByID(ctx, courseID)
	if err != nil {
		return err
	}
	if actor.Role == domain.RoleInstructor && course.InstructorID == actor.UserID {
		return nil
	}

	enr, err := s.enrollments.GetByUserAndCourse(ctx, actor.UserID, courseID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.NewForbiddenError("active enrollment is required to access this course")
		}
		return err
	}
	if enr.Status != domain.EnrollmentStatusActive {
		return domain.NewForbiddenError("enrollment is not active; complete payment verification first")
	}
	return nil
}
