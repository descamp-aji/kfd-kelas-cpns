package domain

import "time"

type ContentType string

const (
	ContentTypeVideo   ContentType = "video"
	ContentTypeArticle ContentType = "article"
	ContentTypeQuiz    ContentType = "quiz"
)

func (c ContentType) IsValid() bool {
	switch c {
	case ContentTypeVideo, ContentTypeArticle, ContentTypeQuiz:
		return true
	default:
		return false
	}
}

type Course struct {
	ID           uint64    `json:"id"`
	InstructorID uint64    `json:"instructor_id"`
	Title        string    `json:"title"`
	Slug         string    `json:"slug"`
	Description  string    `json:"description"`
	ThumbnailURL *string   `json:"thumbnail_url,omitempty"`
	Price        uint64    `json:"price"`
	IsPublished  bool      `json:"is_published"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Section struct {
	ID        uint64    `json:"id"`
	CourseID  uint64    `json:"course_id"`
	Title     string    `json:"title"`
	SortOrder uint32    `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	Lessons   []Lesson  `json:"lessons,omitempty"`
}

type Lesson struct {
	ID              uint64      `json:"id"`
	SectionID       uint64      `json:"section_id"`
	CourseID        uint64      `json:"course_id,omitempty"`
	Title           string      `json:"title"`
	ContentType     ContentType `json:"content_type"`
	VideoURL        *string     `json:"video_url,omitempty"`
	BodyText        *string     `json:"body_text,omitempty"`
	DurationMinutes uint32      `json:"duration_minutes"`
	IsPreview       bool        `json:"is_preview"`
	SortOrder       uint32      `json:"sort_order"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
}

type LessonProgress struct {
	ID          uint64     `json:"id"`
	UserID      uint64     `json:"user_id"`
	LessonID    uint64     `json:"lesson_id"`
	IsCompleted bool       `json:"is_completed"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type CourseDetail struct {
	Course   Course    `json:"course"`
	Sections []Section `json:"sections"`
}

type CreateCourseRequest struct {
	Title        string  `json:"title"`
	Slug         string  `json:"slug"`
	Description  string  `json:"description"`
	ThumbnailURL *string `json:"thumbnail_url"`
	Price        uint64  `json:"price"`
	IsPublished  bool    `json:"is_published"`
}

type UpdateCourseRequest struct {
	Title        string  `json:"title"`
	Description  string  `json:"description"`
	ThumbnailURL *string `json:"thumbnail_url"`
	Price        uint64  `json:"price"`
	IsPublished  bool    `json:"is_published"`
}

type CreateSectionRequest struct {
	Title     string `json:"title"`
	SortOrder uint32 `json:"sort_order"`
}

type CreateLessonRequest struct {
	Title           string      `json:"title"`
	ContentType     ContentType `json:"content_type"`
	VideoURL        *string     `json:"video_url"`
	BodyText        *string     `json:"body_text"`
	DurationMinutes uint32      `json:"duration_minutes"`
	IsPreview       bool        `json:"is_preview"`
	SortOrder       uint32      `json:"sort_order"`
}

type LessonCompletionResponse struct {
	LessonID         uint64     `json:"lesson_id"`
	CourseID         uint64     `json:"course_id"`
	IsCompleted      bool       `json:"is_completed"`
	CompletedAt      *time.Time `json:"completed_at,omitempty"`
	CompletedLessons int        `json:"completed_lessons"`
	TotalLessons     int        `json:"total_lessons"`
	ProgressPercent  float64    `json:"progress_percent"`
}
