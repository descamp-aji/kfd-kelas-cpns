package domain

import "time"

type LiveSessionStatus string

const (
	LiveSessionStatusScheduled LiveSessionStatus = "scheduled"
	LiveSessionStatusLive      LiveSessionStatus = "live"
	LiveSessionStatusCompleted LiveSessionStatus = "completed"
	LiveSessionStatusCancelled LiveSessionStatus = "cancelled"
)

func (s LiveSessionStatus) IsValid() bool {
	switch s {
	case LiveSessionStatusScheduled, LiveSessionStatusLive, LiveSessionStatusCompleted, LiveSessionStatusCancelled:
		return true
	default:
		return false
	}
}

type LiveSession struct {
	ID             uint64            `json:"id"`
	CourseID       uint64            `json:"course_id"`
	InstructorID   uint64            `json:"instructor_id"`
	Title          string            `json:"title"`
	ScheduledStart time.Time         `json:"scheduled_start"`
	ScheduledEnd   time.Time         `json:"scheduled_end"`
	MeetingURL     *string           `json:"meeting_url,omitempty"`
	RecordingURL   *string           `json:"recording_url,omitempty"`
	Status         LiveSessionStatus `json:"status"`
}

type CreateLiveSessionRequest struct {
	Title          string    `json:"title"`
	ScheduledStart time.Time `json:"scheduled_start"`
	ScheduledEnd   time.Time `json:"scheduled_end"`
	MeetingURL     *string   `json:"meeting_url"`
	RecordingURL   *string   `json:"recording_url"`
}
