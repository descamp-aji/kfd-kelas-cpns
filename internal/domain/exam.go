package domain

import (
	"encoding/json"
	"time"
)

type ExamType string

const (
	ExamTypePractice ExamType = "practice"
	ExamTypeTryout   ExamType = "tryout"
)

func (t ExamType) IsValid() bool {
	return t == ExamTypePractice || t == ExamTypeTryout
}

type ExamCategory string

const (
	ExamCategoryTWK   ExamCategory = "TWK"
	ExamCategoryTIU   ExamCategory = "TIU"
	ExamCategoryTKP   ExamCategory = "TKP"
	ExamCategoryOther ExamCategory = "OTHER"
)

func (c ExamCategory) IsValid() bool {
	switch c {
	case ExamCategoryTWK, ExamCategoryTIU, ExamCategoryTKP, ExamCategoryOther:
		return true
	default:
		return false
	}
}

type ExamAttemptStatus string

const (
	ExamAttemptInProgress ExamAttemptStatus = "in_progress"
	ExamAttemptSubmitted  ExamAttemptStatus = "submitted"
)

type ExamOption struct {
	Key   string `json:"key"`
	Text  string `json:"text"`
	Score int    `json:"score,omitempty"` // Used for TKP weighted scoring (1-5); hidden during active attempt.
}

type PublicExamOption struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

type ExamPackage struct {
	ID              uint64    `json:"id"`
	CourseID        uint64    `json:"course_id"`
	Title           string    `json:"title"`
	ExamType        ExamType  `json:"exam_type"`
	DurationMinutes uint32    `json:"duration_minutes"`
	IsPublished     bool      `json:"is_published"`
	CreatedAt       time.Time `json:"created_at"`
}

type ExamQuestion struct {
	ID            uint64          `json:"id"`
	ExamPackageID uint64          `json:"exam_package_id"`
	CategoryCode  ExamCategory    `json:"category_code"`
	QuestionText  string          `json:"question_text"`
	OptionsJSON   json.RawMessage `json:"options_json"`
	CorrectOption string          `json:"correct_option"`
	Explanation   *string         `json:"explanation,omitempty"`
	SortOrder     uint32          `json:"sort_order"`
}

// AttemptQuestionDTO intentionally omits correct_option, explanation, and TKP option scores.
type AttemptQuestionDTO struct {
	ID           uint64             `json:"id"`
	CategoryCode ExamCategory       `json:"category_code"`
	QuestionText string             `json:"question_text"`
	Options      []PublicExamOption `json:"options"`
	SortOrder    uint32             `json:"sort_order"`
}

type ExamAttempt struct {
	ID            uint64            `json:"id"`
	UserID        uint64            `json:"user_id"`
	ExamPackageID uint64            `json:"exam_package_id"`
	StartedAt     time.Time         `json:"started_at"`
	SubmittedAt   *time.Time        `json:"submitted_at,omitempty"`
	TotalScore    int               `json:"total_score"`
	Status        ExamAttemptStatus `json:"status"`
}

type ExamAttemptAnswer struct {
	ID             uint64 `json:"id"`
	AttemptID      uint64 `json:"attempt_id"`
	QuestionID     uint64 `json:"question_id"`
	SelectedOption string `json:"selected_option"`
	IsCorrect      bool   `json:"is_correct"`
	ScoreEarned    int    `json:"score_earned"`
}

type StartAttemptResponse struct {
	Attempt         ExamAttempt          `json:"attempt"`
	ExamTitle       string               `json:"exam_title"`
	DurationMinutes uint32               `json:"duration_minutes"`
	ExpiresAt       time.Time            `json:"expires_at"`
	Questions       []AttemptQuestionDTO `json:"questions"`
}

type SubmitAnswerInput struct {
	QuestionID     uint64 `json:"question_id"`
	SelectedOption string `json:"selected_option"`
}

type SubmitAttemptRequest struct {
	Answers []SubmitAnswerInput `json:"answers"`
}

type CategoryScoreSummary struct {
	Category       ExamCategory `json:"category"`
	TotalQuestions int          `json:"total_questions"`
	CorrectCount   int          `json:"correct_count"`
	Score          int          `json:"score"`
}

type QuestionReviewDTO struct {
	QuestionID     uint64       `json:"question_id"`
	CategoryCode   ExamCategory `json:"category_code"`
	QuestionText   string       `json:"question_text"`
	SelectedOption string       `json:"selected_option"`
	CorrectOption  string       `json:"correct_option"`
	IsCorrect      bool         `json:"is_correct"`
	ScoreEarned    int          `json:"score_earned"`
	Explanation    *string      `json:"explanation,omitempty"`
}

type SubmitAttemptResponse struct {
	Attempt        ExamAttempt            `json:"attempt"`
	TotalScore     int                    `json:"total_score"`
	CategoryScores []CategoryScoreSummary `json:"category_scores"`
	Reviews        []QuestionReviewDTO    `json:"reviews"`
}

type CreateExamPackageRequest struct {
	Title           string   `json:"title"`
	ExamType        ExamType `json:"exam_type"`
	DurationMinutes uint32   `json:"duration_minutes"`
	IsPublished     bool     `json:"is_published"`
}

type CreateExamQuestionRequest struct {
	CategoryCode  ExamCategory `json:"category_code"`
	QuestionText  string       `json:"question_text"`
	Options       []ExamOption `json:"options"`
	CorrectOption string       `json:"correct_option"`
	Explanation   *string      `json:"explanation"`
	SortOrder     uint32       `json:"sort_order"`
}
