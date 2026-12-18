package domain

import "time"

type EnrollmentStatus string

const (
	EnrollmentStatusActive  EnrollmentStatus = "active"
	EnrollmentStatusPending EnrollmentStatus = "pending"
	EnrollmentStatusExpired EnrollmentStatus = "expired"
)

type Enrollment struct {
	ID         uint64           `json:"id"`
	UserID     uint64           `json:"user_id"`
	CourseID   uint64           `json:"course_id"`
	Status     EnrollmentStatus `json:"status"`
	EnrolledAt *time.Time       `json:"enrolled_at,omitempty"`
}
