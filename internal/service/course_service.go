package service

import (
	"context"
	"regexp"
	"strings"

	"github.com/kelas-cpns/api/internal/domain"
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type CourseService struct {
	courses domain.CourseRepository
}

func NewCourseService(courses domain.CourseRepository) *CourseService {
	return &CourseService{courses: courses}
}

func (s *CourseService) ListPublished(ctx context.Context, limit, offset int) ([]domain.Course, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.courses.ListPublished(ctx, limit, offset)
}

func (s *CourseService) GetDetailBySlug(ctx context.Context, slug string, actor *domain.AuthClaims) (*domain.CourseDetail, error) {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return nil, domain.NewValidationError("slug is required")
	}

	course, err := s.courses.GetBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	if !course.IsPublished {
		if actor == nil || !canManageCourse(*actor, course) {
			return nil, domain.NewNotFoundError("course")
		}
	}

	sections, err := s.courses.ListSectionsWithLessons(ctx, course.ID)
	if err != nil {
		return nil, err
	}

	return &domain.CourseDetail{
		Course:   *course,
		Sections: sections,
	}, nil
}

func (s *CourseService) CreateCourse(ctx context.Context, actor domain.AuthClaims, req domain.CreateCourseRequest) (*domain.Course, error) {
	if actor.Role != domain.RoleInstructor && actor.Role != domain.RoleAdmin {
		return nil, domain.NewForbiddenError("only instructors or admins can create courses")
	}

	title := strings.TrimSpace(req.Title)
	slug := strings.ToLower(strings.TrimSpace(req.Slug))
	desc := strings.TrimSpace(req.Description)

	if len(title) < 3 || len(title) > 200 {
		return nil, domain.NewValidationError("title must be between 3 and 200 characters")
	}
	if !slugPattern.MatchString(slug) {
		return nil, domain.NewValidationError("slug must contain lowercase letters, numbers, and hyphens only")
	}
	if desc == "" {
		return nil, domain.NewValidationError("description is required")
	}

	course := &domain.Course{
		InstructorID: actor.UserID,
		Title:        title,
		Slug:         slug,
		Description:  desc,
		ThumbnailURL: req.ThumbnailURL,
		Price:        req.Price,
		IsPublished:  req.IsPublished,
	}
	if err := s.courses.Create(ctx, course); err != nil {
		return nil, err
	}
	return course, nil
}

func (s *CourseService) UpdateCourse(ctx context.Context, actor domain.AuthClaims, courseID uint64, req domain.UpdateCourseRequest) (*domain.Course, error) {
	course, err := s.courses.GetByID(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if !canManageCourse(actor, course) {
		return nil, domain.NewForbiddenError("you do not have permission to manage this course")
	}

	title := strings.TrimSpace(req.Title)
	desc := strings.TrimSpace(req.Description)
	if len(title) < 3 || len(title) > 200 {
		return nil, domain.NewValidationError("title must be between 3 and 200 characters")
	}
	if desc == "" {
		return nil, domain.NewValidationError("description is required")
	}

	course.Title = title
	course.Description = desc
	course.ThumbnailURL = req.ThumbnailURL
	course.Price = req.Price
	course.IsPublished = req.IsPublished

	if err := s.courses.Update(ctx, course); err != nil {
		return nil, err
	}
	return course, nil
}

func (s *CourseService) CreateSection(ctx context.Context, actor domain.AuthClaims, courseID uint64, req domain.CreateSectionRequest) (*domain.Section, error) {
	course, err := s.courses.GetByID(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if !canManageCourse(actor, course) {
		return nil, domain.NewForbiddenError("you do not have permission to manage this course")
	}

	title := strings.TrimSpace(req.Title)
	if len(title) < 2 || len(title) > 200 {
		return nil, domain.NewValidationError("section title must be between 2 and 200 characters")
	}

	section := &domain.Section{
		CourseID:  courseID,
		Title:     title,
		SortOrder: req.SortOrder,
	}
	if err := s.courses.CreateSection(ctx, section); err != nil {
		return nil, err
	}
	return section, nil
}

func (s *CourseService) CreateLesson(ctx context.Context, actor domain.AuthClaims, sectionID uint64, req domain.CreateLessonRequest) (*domain.Lesson, error) {
	section, err := s.courses.GetSectionByID(ctx, sectionID)
	if err != nil {
		return nil, err
	}
	course, err := s.courses.GetByID(ctx, section.CourseID)
	if err != nil {
		return nil, err
	}
	if !canManageCourse(actor, course) {
		return nil, domain.NewForbiddenError("you do not have permission to manage this course")
	}

	title := strings.TrimSpace(req.Title)
	if len(title) < 2 || len(title) > 200 {
		return nil, domain.NewValidationError("lesson title must be between 2 and 200 characters")
	}
	if !req.ContentType.IsValid() {
		return nil, domain.NewValidationError("content_type must be video, article, or quiz")
	}

	lesson := &domain.Lesson{
		SectionID:       sectionID,
		CourseID:        section.CourseID,
		Title:           title,
		ContentType:     req.ContentType,
		VideoURL:        req.VideoURL,
		BodyText:        req.BodyText,
		DurationMinutes: req.DurationMinutes,
		IsPreview:       req.IsPreview,
		SortOrder:       req.SortOrder,
	}
	if err := s.courses.CreateLesson(ctx, lesson); err != nil {
		return nil, err
	}
	return lesson, nil
}

func canManageCourse(actor domain.AuthClaims, course *domain.Course) bool {
	if actor.Role == domain.RoleAdmin {
		return true
	}
	return actor.Role == domain.RoleInstructor && course.InstructorID == actor.UserID
}
