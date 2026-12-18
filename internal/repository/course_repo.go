package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/kelas-cpns/api/internal/domain"
)

type CourseRepo struct {
	db *sql.DB
}

func NewCourseRepo(db *sql.DB) *CourseRepo {
	return &CourseRepo{db: db}
}

func (r *CourseRepo) ListPublished(ctx context.Context, limit, offset int) ([]domain.Course, error) {
	const query = `
		SELECT id, instructor_id, title, slug, description, thumbnail_url, price, is_published, created_at, updated_at
		FROM courses
		WHERE is_published = TRUE
		ORDER BY created_at DESC, id DESC
		LIMIT ? OFFSET ?`

	rows, err := executor(ctx, r.db).QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list published courses: %w", err)
	}
	defer rows.Close()

	courses := make([]domain.Course, 0)
	for rows.Next() {
		var c domain.Course
		var thumb sql.NullString
		if err := rows.Scan(
			&c.ID, &c.InstructorID, &c.Title, &c.Slug, &c.Description, &thumb,
			&c.Price, &c.IsPublished, &c.CreatedAt, &c.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan course: %w", err)
		}
		if thumb.Valid {
			c.ThumbnailURL = &thumb.String
		}
		courses = append(courses, c)
	}
	return courses, rows.Err()
}

func (r *CourseRepo) GetBySlug(ctx context.Context, slug string) (*domain.Course, error) {
	const query = `
		SELECT id, instructor_id, title, slug, description, thumbnail_url, price, is_published, created_at, updated_at
		FROM courses
		WHERE slug = ?`

	var c domain.Course
	var thumb sql.NullString
	err := executor(ctx, r.db).QueryRowContext(ctx, query, slug).Scan(
		&c.ID, &c.InstructorID, &c.Title, &c.Slug, &c.Description, &thumb,
		&c.Price, &c.IsPublished, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.NewNotFoundError("course")
	}
	if err != nil {
		return nil, fmt.Errorf("get course by slug: %w", err)
	}
	if thumb.Valid {
		c.ThumbnailURL = &thumb.String
	}
	return &c, nil
}

func (r *CourseRepo) GetByID(ctx context.Context, id uint64) (*domain.Course, error) {
	const query = `
		SELECT id, instructor_id, title, slug, description, thumbnail_url, price, is_published, created_at, updated_at
		FROM courses
		WHERE id = ?`

	var c domain.Course
	var thumb sql.NullString
	err := executor(ctx, r.db).QueryRowContext(ctx, query, id).Scan(
		&c.ID, &c.InstructorID, &c.Title, &c.Slug, &c.Description, &thumb,
		&c.Price, &c.IsPublished, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.NewNotFoundError("course")
	}
	if err != nil {
		return nil, fmt.Errorf("get course by id: %w", err)
	}
	if thumb.Valid {
		c.ThumbnailURL = &thumb.String
	}
	return &c, nil
}

func (r *CourseRepo) Create(ctx context.Context, course *domain.Course) error {
	const query = `
		INSERT INTO courses (instructor_id, title, slug, description, thumbnail_url, price, is_published)
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	res, err := executor(ctx, r.db).ExecContext(
		ctx, query,
		course.InstructorID, course.Title, course.Slug, course.Description,
		course.ThumbnailURL, course.Price, course.IsPublished,
	)
	if err != nil {
		if isDuplicateEntry(err) {
			return domain.NewConflictError("course slug already exists")
		}
		return fmt.Errorf("create course: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("create course last insert id: %w", err)
	}
	course.ID = uint64(id)
	return nil
}

func (r *CourseRepo) Update(ctx context.Context, course *domain.Course) error {
	const query = `
		UPDATE courses
		SET title = ?, description = ?, thumbnail_url = ?, price = ?, is_published = ?
		WHERE id = ?`

	res, err := executor(ctx, r.db).ExecContext(
		ctx, query,
		course.Title, course.Description, course.ThumbnailURL, course.Price, course.IsPublished, course.ID,
	)
	if err != nil {
		return fmt.Errorf("update course: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("update course rows affected: %w", err)
	}
	if affected == 0 {
		return domain.NewNotFoundError("course")
	}
	return nil
}

func (r *CourseRepo) CreateSection(ctx context.Context, section *domain.Section) error {
	const query = `INSERT INTO sections (course_id, title, sort_order) VALUES (?, ?, ?)`
	res, err := executor(ctx, r.db).ExecContext(ctx, query, section.CourseID, section.Title, section.SortOrder)
	if err != nil {
		return fmt.Errorf("create section: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("create section last insert id: %w", err)
	}
	section.ID = uint64(id)
	return nil
}

func (r *CourseRepo) GetSectionByID(ctx context.Context, sectionID uint64) (*domain.Section, error) {
	const query = `SELECT id, course_id, title, sort_order, created_at FROM sections WHERE id = ?`
	var s domain.Section
	err := executor(ctx, r.db).QueryRowContext(ctx, query, sectionID).Scan(
		&s.ID, &s.CourseID, &s.Title, &s.SortOrder, &s.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.NewNotFoundError("section")
	}
	if err != nil {
		return nil, fmt.Errorf("get section by id: %w", err)
	}
	return &s, nil
}

func (r *CourseRepo) ListSectionsWithLessons(ctx context.Context, courseID uint64) ([]domain.Section, error) {
	const secQuery = `
		SELECT id, course_id, title, sort_order, created_at
		FROM sections
		WHERE course_id = ?
		ORDER BY sort_order ASC, id ASC`

	secRows, err := executor(ctx, r.db).QueryContext(ctx, secQuery, courseID)
	if err != nil {
		return nil, fmt.Errorf("list sections: %w", err)
	}
	defer secRows.Close()

	sections := make([]domain.Section, 0)
	secIndex := make(map[uint64]int)
	for secRows.Next() {
		var s domain.Section
		if err := secRows.Scan(&s.ID, &s.CourseID, &s.Title, &s.SortOrder, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan section: %w", err)
		}
		s.Lessons = make([]domain.Lesson, 0)
		secIndex[s.ID] = len(sections)
		sections = append(sections, s)
	}
	if err := secRows.Err(); err != nil {
		return nil, err
	}
	if len(sections) == 0 {
		return sections, nil
	}

	// Only expose lesson metadata in syllabus; body_text and video_url are fetched via GetLessonByID after access checks.
	const lessonQuery = `
		SELECT l.id, l.section_id, s.course_id, l.title, l.content_type, l.duration_minutes, l.is_preview, l.sort_order, l.created_at, l.updated_at
		FROM lessons l
		INNER JOIN sections s ON s.id = l.section_id
		WHERE s.course_id = ?
		ORDER BY l.sort_order ASC, l.id ASC`

	lRows, err := executor(ctx, r.db).QueryContext(ctx, lessonQuery, courseID)
	if err != nil {
		return nil, fmt.Errorf("list lessons: %w", err)
	}
	defer lRows.Close()

	for lRows.Next() {
		var l domain.Lesson
		if err := lRows.Scan(
			&l.ID, &l.SectionID, &l.CourseID, &l.Title, &l.ContentType,
			&l.DurationMinutes, &l.IsPreview, &l.SortOrder, &l.CreatedAt, &l.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan lesson: %w", err)
		}
		if idx, ok := secIndex[l.SectionID]; ok {
			sections[idx].Lessons = append(sections[idx].Lessons, l)
		}
	}
	return sections, lRows.Err()
}

func (r *CourseRepo) CreateLesson(ctx context.Context, lesson *domain.Lesson) error {
	const query = `
		INSERT INTO lessons (section_id, title, content_type, video_url, body_text, duration_minutes, is_preview, sort_order)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	res, err := executor(ctx, r.db).ExecContext(
		ctx, query,
		lesson.SectionID, lesson.Title, lesson.ContentType, lesson.VideoURL,
		lesson.BodyText, lesson.DurationMinutes, lesson.IsPreview, lesson.SortOrder,
	)
	if err != nil {
		return fmt.Errorf("create lesson: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("create lesson last insert id: %w", err)
	}
	lesson.ID = uint64(id)
	return nil
}

func (r *CourseRepo) GetLessonByID(ctx context.Context, lessonID uint64) (*domain.Lesson, error) {
	const query = `
		SELECT l.id, l.section_id, s.course_id, l.title, l.content_type, l.video_url, l.body_text, l.duration_minutes, l.is_preview, l.sort_order, l.created_at, l.updated_at
		FROM lessons l
		INNER JOIN sections s ON s.id = l.section_id
		WHERE l.id = ?`

	var l domain.Lesson
	var videoURL, bodyText sql.NullString
	err := executor(ctx, r.db).QueryRowContext(ctx, query, lessonID).Scan(
		&l.ID, &l.SectionID, &l.CourseID, &l.Title, &l.ContentType, &videoURL, &bodyText,
		&l.DurationMinutes, &l.IsPreview, &l.SortOrder, &l.CreatedAt, &l.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.NewNotFoundError("lesson")
	}
	if err != nil {
		return nil, fmt.Errorf("get lesson by id: %w", err)
	}
	if videoURL.Valid {
		l.VideoURL = &videoURL.String
	}
	if bodyText.Valid {
		l.BodyText = &bodyText.String
	}
	return &l, nil
}

func (r *CourseRepo) UpsertLessonProgress(ctx context.Context, userID, lessonID uint64) (*domain.LessonProgress, error) {
	const upsertQuery = `
		INSERT INTO lesson_progress (user_id, lesson_id, is_completed, completed_at)
		VALUES (?, ?, TRUE, NOW())
		ON DUPLICATE KEY UPDATE
			is_completed = TRUE,
			completed_at = COALESCE(completed_at, NOW())`

	if _, err := executor(ctx, r.db).ExecContext(ctx, upsertQuery, userID, lessonID); err != nil {
		return nil, fmt.Errorf("upsert lesson progress: %w", err)
	}

	const selectQuery = `
		SELECT id, user_id, lesson_id, is_completed, completed_at
		FROM lesson_progress
		WHERE user_id = ? AND lesson_id = ?`

	var p domain.LessonProgress
	var completedAt sql.NullTime
	err := executor(ctx, r.db).QueryRowContext(ctx, selectQuery, userID, lessonID).Scan(
		&p.ID, &p.UserID, &p.LessonID, &p.IsCompleted, &completedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("select lesson progress: %w", err)
	}
	if completedAt.Valid {
		p.CompletedAt = &completedAt.Time
	}
	return &p, nil
}

func (r *CourseRepo) CountCourseProgress(ctx context.Context, userID, courseID uint64) (int, int, error) {
	const query = `
		SELECT
			COUNT(l.id) AS total_lessons,
			COALESCE(SUM(CASE WHEN lp.is_completed = TRUE THEN 1 ELSE 0 END), 0) AS completed_lessons
		FROM lessons l
		INNER JOIN sections s ON s.id = l.section_id
		LEFT JOIN lesson_progress lp ON lp.lesson_id = l.id AND lp.user_id = ?
		WHERE s.course_id = ?`

	var total, completed int
	if err := executor(ctx, r.db).QueryRowContext(ctx, query, userID, courseID).Scan(&total, &completed); err != nil {
		return 0, 0, fmt.Errorf("count course progress: %w", err)
	}
	return completed, total, nil
}
