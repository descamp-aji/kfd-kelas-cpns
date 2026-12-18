package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/kelas-cpns/api/internal/domain"
)

type ExamRepo struct {
	db *sql.DB
}

func NewExamRepo(db *sql.DB) *ExamRepo {
	return &ExamRepo{db: db}
}

func (r *ExamRepo) ListPackagesByCourseID(ctx context.Context, courseID uint64, onlyPublished bool) ([]domain.ExamPackage, error) {
	query := `
		SELECT id, course_id, title, exam_type, duration_minutes, is_published, created_at
		FROM exam_packages
		WHERE course_id = ?`
	if onlyPublished {
		query += ` AND is_published = TRUE`
	}
	query += ` ORDER BY id ASC`

	rows, err := executor(ctx, r.db).QueryContext(ctx, query, courseID)
	if err != nil {
		return nil, fmt.Errorf("list exam packages: %w", err)
	}
	defer rows.Close()

	pkgs := make([]domain.ExamPackage, 0)
	for rows.Next() {
		var p domain.ExamPackage
		if err := rows.Scan(
			&p.ID, &p.CourseID, &p.Title, &p.ExamType,
			&p.DurationMinutes, &p.IsPublished, &p.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan exam package: %w", err)
		}
		pkgs = append(pkgs, p)
	}
	return pkgs, rows.Err()
}

func (r *ExamRepo) GetPackageByID(ctx context.Context, packageID uint64) (*domain.ExamPackage, error) {
	const query = `
		SELECT id, course_id, title, exam_type, duration_minutes, is_published, created_at
		FROM exam_packages
		WHERE id = ?`

	var p domain.ExamPackage
	err := executor(ctx, r.db).QueryRowContext(ctx, query, packageID).Scan(
		&p.ID, &p.CourseID, &p.Title, &p.ExamType,
		&p.DurationMinutes, &p.IsPublished, &p.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.NewNotFoundError("exam package")
	}
	if err != nil {
		return nil, fmt.Errorf("get exam package: %w", err)
	}
	return &p, nil
}

func (r *ExamRepo) CreatePackage(ctx context.Context, pkg *domain.ExamPackage) error {
	const query = `
		INSERT INTO exam_packages (course_id, title, exam_type, duration_minutes, is_published)
		VALUES (?, ?, ?, ?, ?)`

	res, err := executor(ctx, r.db).ExecContext(
		ctx, query,
		pkg.CourseID, pkg.Title, pkg.ExamType, pkg.DurationMinutes, pkg.IsPublished,
	)
	if err != nil {
		return fmt.Errorf("create exam package: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("create exam package last insert id: %w", err)
	}
	pkg.ID = uint64(id)
	return nil
}

func (r *ExamRepo) CreateQuestion(ctx context.Context, q *domain.ExamQuestion) error {
	const query = `
		INSERT INTO exam_questions (exam_package_id, category_code, question_text, options_json, correct_option, explanation, sort_order)
		VALUES (?, ?, ?, ?, ?, ?, ?)`

	res, err := executor(ctx, r.db).ExecContext(
		ctx, query,
		q.ExamPackageID, q.CategoryCode, q.QuestionText, string(q.OptionsJSON),
		q.CorrectOption, q.Explanation, q.SortOrder,
	)
	if err != nil {
		return fmt.Errorf("create exam question: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("create exam question last insert id: %w", err)
	}
	q.ID = uint64(id)
	return nil
}

func (r *ExamRepo) ListQuestionsByPackageID(ctx context.Context, packageID uint64) ([]domain.ExamQuestion, error) {
	const query = `
		SELECT id, exam_package_id, category_code, question_text, options_json, correct_option, explanation, sort_order
		FROM exam_questions
		WHERE exam_package_id = ?
		ORDER BY sort_order ASC, id ASC`

	rows, err := executor(ctx, r.db).QueryContext(ctx, query, packageID)
	if err != nil {
		return nil, fmt.Errorf("list exam questions: %w", err)
	}
	defer rows.Close()

	questions := make([]domain.ExamQuestion, 0)
	for rows.Next() {
		var q domain.ExamQuestion
		var optionsBytes []byte
		var explanation sql.NullString
		if err := rows.Scan(
			&q.ID, &q.ExamPackageID, &q.CategoryCode, &q.QuestionText,
			&optionsBytes, &q.CorrectOption, &explanation, &q.SortOrder,
		); err != nil {
			return nil, fmt.Errorf("scan exam question: %w", err)
		}
		q.OptionsJSON = optionsBytes
		if explanation.Valid {
			q.Explanation = &explanation.String
		}
		questions = append(questions, q)
	}
	return questions, rows.Err()
}

func (r *ExamRepo) CreateAttempt(ctx context.Context, attempt *domain.ExamAttempt) error {
	const query = `
		INSERT INTO exam_attempts (user_id, exam_package_id, started_at, status)
		VALUES (?, ?, ?, ?)`

	res, err := executor(ctx, r.db).ExecContext(
		ctx, query,
		attempt.UserID, attempt.ExamPackageID, attempt.StartedAt, attempt.Status,
	)
	if err != nil {
		return fmt.Errorf("create exam attempt: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("create exam attempt last insert id: %w", err)
	}
	attempt.ID = uint64(id)
	return nil
}

func (r *ExamRepo) GetAttemptByIDForUpdate(ctx context.Context, attemptID uint64) (*domain.ExamAttempt, error) {
	const query = `
		SELECT id, user_id, exam_package_id, started_at, submitted_at, total_score, status
		FROM exam_attempts
		WHERE id = ?
		FOR UPDATE`

	var a domain.ExamAttempt
	var submittedAt sql.NullTime
	err := executor(ctx, r.db).QueryRowContext(ctx, query, attemptID).Scan(
		&a.ID, &a.UserID, &a.ExamPackageID, &a.StartedAt, &submittedAt, &a.TotalScore, &a.Status,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, domain.NewNotFoundError("exam attempt")
	}
	if err != nil {
		return nil, fmt.Errorf("get exam attempt: %w", err)
	}
	if submittedAt.Valid {
		a.SubmittedAt = &submittedAt.Time
	}
	return &a, nil
}

func (r *ExamRepo) SaveAttemptAnswers(ctx context.Context, answers []domain.ExamAttemptAnswer) error {
	const query = `
		INSERT INTO exam_attempt_answers (attempt_id, question_id, selected_option, is_correct, score_earned)
		VALUES (?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			selected_option = VALUES(selected_option),
			is_correct = VALUES(is_correct),
			score_earned = VALUES(score_earned)`

	exec := executor(ctx, r.db)
	for _, ans := range answers {
		if _, err := exec.ExecContext(
			ctx, query,
			ans.AttemptID, ans.QuestionID, ans.SelectedOption, ans.IsCorrect, ans.ScoreEarned,
		); err != nil {
			return fmt.Errorf("save exam attempt answer: %w", err)
		}
	}
	return nil
}

func (r *ExamRepo) CompleteAttempt(ctx context.Context, attemptID uint64, totalScore int) error {
	const query = `
		UPDATE exam_attempts
		SET status = 'submitted', submitted_at = NOW(), total_score = ?
		WHERE id = ?`

	res, err := executor(ctx, r.db).ExecContext(ctx, query, totalScore, attemptID)
	if err != nil {
		return fmt.Errorf("complete exam attempt: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("complete exam attempt rows affected: %w", err)
	}
	if affected == 0 {
		return domain.NewNotFoundError("exam attempt")
	}
	return nil
}
