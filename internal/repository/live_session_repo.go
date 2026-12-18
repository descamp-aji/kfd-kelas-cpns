package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/kelas-cpns/api/internal/domain"
)

type LiveSessionRepo struct {
	db *sql.DB
}

func NewLiveSessionRepo(db *sql.DB) *LiveSessionRepo {
	return &LiveSessionRepo{db: db}
}

func (r *LiveSessionRepo) ListByCourseID(ctx context.Context, courseID uint64) ([]domain.LiveSession, error) {
	const query = `
		SELECT id, course_id, instructor_id, title, scheduled_start, scheduled_end, meeting_url, recording_url, status
		FROM live_sessions
		WHERE course_id = ?
		ORDER BY scheduled_start ASC, id ASC`

	rows, err := executor(ctx, r.db).QueryContext(ctx, query, courseID)
	if err != nil {
		return nil, fmt.Errorf("list live sessions: %w", err)
	}
	defer rows.Close()

	sessions := make([]domain.LiveSession, 0)
	for rows.Next() {
		var s domain.LiveSession
		var meetingURL, recordingURL sql.NullString
		if err := rows.Scan(
			&s.ID, &s.CourseID, &s.InstructorID, &s.Title,
			&s.ScheduledStart, &s.ScheduledEnd, &meetingURL, &recordingURL, &s.Status,
		); err != nil {
			return nil, fmt.Errorf("scan live session: %w", err)
		}
		if meetingURL.Valid {
			s.MeetingURL = &meetingURL.String
		}
		if recordingURL.Valid {
			s.RecordingURL = &recordingURL.String
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}

func (r *LiveSessionRepo) Create(ctx context.Context, session *domain.LiveSession) error {
	const query = `
		INSERT INTO live_sessions (course_id, instructor_id, title, scheduled_start, scheduled_end, meeting_url, recording_url, status)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`

	res, err := executor(ctx, r.db).ExecContext(
		ctx, query,
		session.CourseID, session.InstructorID, session.Title,
		session.ScheduledStart, session.ScheduledEnd,
		session.MeetingURL, session.RecordingURL, session.Status,
	)
	if err != nil {
		return fmt.Errorf("create live session: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("create live session last insert id: %w", err)
	}
	session.ID = uint64(id)
	return nil
}
