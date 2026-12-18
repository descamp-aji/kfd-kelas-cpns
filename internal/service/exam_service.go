package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/kelas-cpns/api/internal/domain"
)

type ExamService struct {
	txManager   domain.TxManager
	courses     domain.CourseRepository
	enrollments domain.EnrollmentRepository
	exams       domain.ExamRepository
}

func NewExamService(
	txManager domain.TxManager,
	courses domain.CourseRepository,
	enrollments domain.EnrollmentRepository,
	exams domain.ExamRepository,
) *ExamService {
	return &ExamService{
		txManager:   txManager,
		courses:     courses,
		enrollments: enrollments,
		exams:       exams,
	}
}

func (s *ExamService) ListByCourse(ctx context.Context, actor domain.AuthClaims, courseID uint64) ([]domain.ExamPackage, error) {
	course, err := s.courses.GetByID(ctx, courseID)
	if err != nil {
		return nil, err
	}

	canManage := canManageCourse(actor, course)
	if !canManage {
		if err := s.requireActiveEnrollment(ctx, actor.UserID, courseID); err != nil {
			return nil, err
		}
	}

	return s.exams.ListPackagesByCourseID(ctx, courseID, !canManage)
}

func (s *ExamService) CreatePackage(ctx context.Context, actor domain.AuthClaims, courseID uint64, req domain.CreateExamPackageRequest) (*domain.ExamPackage, error) {
	course, err := s.courses.GetByID(ctx, courseID)
	if err != nil {
		return nil, err
	}
	if !canManageCourse(actor, course) {
		return nil, domain.NewForbiddenError("only course instructor or admin can create exam packages")
	}

	title := strings.TrimSpace(req.Title)
	if len(title) < 3 || len(title) > 200 {
		return nil, domain.NewValidationError("title must be between 3 and 200 characters")
	}
	if !req.ExamType.IsValid() {
		return nil, domain.NewValidationError("exam_type must be practice or tryout")
	}
	if req.DurationMinutes == 0 || req.DurationMinutes > 360 {
		return nil, domain.NewValidationError("duration_minutes must be between 1 and 360")
	}

	pkg := &domain.ExamPackage{
		CourseID:        courseID,
		Title:           title,
		ExamType:        req.ExamType,
		DurationMinutes: req.DurationMinutes,
		IsPublished:     req.IsPublished,
	}
	if err := s.exams.CreatePackage(ctx, pkg); err != nil {
		return nil, err
	}
	return pkg, nil
}

func (s *ExamService) CreateQuestion(ctx context.Context, actor domain.AuthClaims, examID uint64, req domain.CreateExamQuestionRequest) (*domain.ExamQuestion, error) {
	pkg, err := s.exams.GetPackageByID(ctx, examID)
	if err != nil {
		return nil, err
	}
	course, err := s.courses.GetByID(ctx, pkg.CourseID)
	if err != nil {
		return nil, err
	}
	if !canManageCourse(actor, course) {
		return nil, domain.NewForbiddenError("only course instructor or admin can add exam questions")
	}

	if !req.CategoryCode.IsValid() {
		return nil, domain.NewValidationError("category_code must be TWK, TIU, TKP, or OTHER")
	}
	if strings.TrimSpace(req.QuestionText) == "" {
		return nil, domain.NewValidationError("question_text is required")
	}
	if len(req.Options) < 2 {
		return nil, domain.NewValidationError("at least 2 options are required")
	}
	correctOpt := strings.ToUpper(strings.TrimSpace(req.CorrectOption))
	if correctOpt == "" {
		return nil, domain.NewValidationError("correct_option is required")
	}

	rawOptions, err := json.Marshal(req.Options)
	if err != nil {
		return nil, domain.NewValidationError("invalid options format")
	}

	q := &domain.ExamQuestion{
		ExamPackageID: examID,
		CategoryCode:  req.CategoryCode,
		QuestionText:  strings.TrimSpace(req.QuestionText),
		OptionsJSON:   rawOptions,
		CorrectOption: correctOpt,
		Explanation:   req.Explanation,
		SortOrder:     req.SortOrder,
	}
	if err := s.exams.CreateQuestion(ctx, q); err != nil {
		return nil, err
	}
	return q, nil
}

// StartAttempt creates an in_progress exam attempt and returns sanitized questions
// strictly WITHOUT correct_option, explanation, or TKP option weights.
func (s *ExamService) StartAttempt(ctx context.Context, actor domain.AuthClaims, examID uint64) (*domain.StartAttemptResponse, error) {
	pkg, err := s.exams.GetPackageByID(ctx, examID)
	if err != nil {
		return nil, err
	}
	course, err := s.courses.GetByID(ctx, pkg.CourseID)
	if err != nil {
		return nil, err
	}

	canManage := canManageCourse(actor, course)
	if !pkg.IsPublished && !canManage {
		return nil, domain.NewNotFoundError("exam package")
	}
	if !canManage {
		if err := s.requireActiveEnrollment(ctx, actor.UserID, pkg.CourseID); err != nil {
			return nil, err
		}
	}

	questions, err := s.exams.ListQuestionsByPackageID(ctx, examID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	attempt := &domain.ExamAttempt{
		UserID:        actor.UserID,
		ExamPackageID: examID,
		StartedAt:     now,
		Status:        domain.ExamAttemptInProgress,
	}
	if err := s.exams.CreateAttempt(ctx, attempt); err != nil {
		return nil, err
	}

	sanitized := make([]domain.AttemptQuestionDTO, 0, len(questions))
	for _, q := range questions {
		opts := parsePublicOptions(q.OptionsJSON)
		sanitized = append(sanitized, domain.AttemptQuestionDTO{
			ID:           q.ID,
			CategoryCode: q.CategoryCode,
			QuestionText: q.QuestionText,
			Options:      opts,
			SortOrder:    q.SortOrder,
		})
	}

	return &domain.StartAttemptResponse{
		Attempt:         *attempt,
		ExamTitle:       pkg.Title,
		DurationMinutes: pkg.DurationMinutes,
		ExpiresAt:       now.Add(time.Duration(pkg.DurationMinutes) * time.Minute),
		Questions:       sanitized,
	}, nil
}

// SubmitAttempt grades answers, computes total and per-category CPNS scores (TWK, TIU, TKP),
// stores answers and attempt status atomically, and returns reviews with explanations.
func (s *ExamService) SubmitAttempt(ctx context.Context, actor domain.AuthClaims, attemptID uint64, req domain.SubmitAttemptRequest) (*domain.SubmitAttemptResponse, error) {
	var result domain.SubmitAttemptResponse

	err := s.txManager.WithTx(ctx, func(txCtx context.Context) error {
		attempt, err := s.exams.GetAttemptByIDForUpdate(txCtx, attemptID)
		if err != nil {
			return err
		}

		// IDOR protection: a student cannot submit another student's exam attempt.
		if actor.Role != domain.RoleAdmin && attempt.UserID != actor.UserID {
			return domain.NewForbiddenError("you cannot submit another user's exam attempt")
		}
		if attempt.Status != domain.ExamAttemptInProgress {
			return domain.NewConflictError("exam attempt has already been submitted")
		}

		questions, err := s.exams.ListQuestionsByPackageID(txCtx, attempt.ExamPackageID)
		if err != nil {
			return err
		}

		answerMap := make(map[uint64]string, len(req.Answers))
		for _, a := range req.Answers {
			answerMap[a.QuestionID] = strings.ToUpper(strings.TrimSpace(a.SelectedOption))
		}

		catOrder := []domain.ExamCategory{
			domain.ExamCategoryTWK,
			domain.ExamCategoryTIU,
			domain.ExamCategoryTKP,
			domain.ExamCategoryOther,
		}
		catStats := make(map[domain.ExamCategory]*domain.CategoryScoreSummary, len(catOrder))
		for _, c := range catOrder {
			catStats[c] = &domain.CategoryScoreSummary{Category: c}
		}

		storedAnswers := make([]domain.ExamAttemptAnswer, 0, len(questions))
		reviews := make([]domain.QuestionReviewDTO, 0, len(questions))
		totalScore := 0

		for _, q := range questions {
			selected := answerMap[q.ID]
			isCorrect, earned := scoreQuestion(q, selected)
			totalScore += earned

			stat := catStats[q.CategoryCode]
			if stat == nil {
				stat = &domain.CategoryScoreSummary{Category: q.CategoryCode}
				catStats[q.CategoryCode] = stat
			}
			stat.TotalQuestions++
			if isCorrect {
				stat.CorrectCount++
			}
			stat.Score += earned

			storedAnswers = append(storedAnswers, domain.ExamAttemptAnswer{
				AttemptID:      attempt.ID,
				QuestionID:     q.ID,
				SelectedOption: selected,
				IsCorrect:      isCorrect,
				ScoreEarned:    earned,
			})
			reviews = append(reviews, domain.QuestionReviewDTO{
				QuestionID:     q.ID,
				CategoryCode:   q.CategoryCode,
				QuestionText:   q.QuestionText,
				SelectedOption: selected,
				CorrectOption:  q.CorrectOption,
				IsCorrect:      isCorrect,
				ScoreEarned:    earned,
				Explanation:    q.Explanation,
			})
		}

		if err := s.exams.SaveAttemptAnswers(txCtx, storedAnswers); err != nil {
			return err
		}
		if err := s.exams.CompleteAttempt(txCtx, attempt.ID, totalScore); err != nil {
			return err
		}

		now := time.Now().UTC()
		attempt.Status = domain.ExamAttemptSubmitted
		attempt.SubmittedAt = &now
		attempt.TotalScore = totalScore

		summaries := make([]domain.CategoryScoreSummary, 0, len(catOrder))
		for _, c := range catOrder {
			if st := catStats[c]; st != nil && st.TotalQuestions > 0 {
				summaries = append(summaries, *st)
			}
		}

		result = domain.SubmitAttemptResponse{
			Attempt:        *attempt,
			TotalScore:     totalScore,
			CategoryScores: summaries,
			Reviews:        reviews,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (s *ExamService) requireActiveEnrollment(ctx context.Context, userID, courseID uint64) error {
	enr, err := s.enrollments.GetByUserAndCourse(ctx, userID, courseID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return domain.NewForbiddenError("active enrollment is required to access exams")
		}
		return err
	}
	if enr.Status != domain.EnrollmentStatusActive {
		return domain.NewForbiddenError("enrollment is not active")
	}
	return nil
}

func parsePublicOptions(raw json.RawMessage) []domain.PublicExamOption {
	var full []domain.ExamOption
	if err := json.Unmarshal(raw, &full); err != nil {
		return []domain.PublicExamOption{}
	}
	out := make([]domain.PublicExamOption, 0, len(full))
	for _, o := range full {
		out = append(out, domain.PublicExamOption{
			Key:  o.Key,
			Text: o.Text,
		})
	}
	return out
}

// scoreQuestion applies standard CPNS SKD scoring rules:
// - TWK & TIU: 5 points for correct answer, 0 otherwise.
// - TKP: weighted option score (1..5) from options_json; 0 if unanswered.
// - OTHER: 1 point for correct answer, 0 otherwise.
func scoreQuestion(q domain.ExamQuestion, selected string) (bool, int) {
	if selected == "" {
		return false, 0
	}
	isCorrect := strings.EqualFold(selected, q.CorrectOption)

	switch q.CategoryCode {
	case domain.ExamCategoryTWK, domain.ExamCategoryTIU:
		if isCorrect {
			return true, 5
		}
		return false, 0
	case domain.ExamCategoryTKP:
		var opts []domain.ExamOption
		if err := json.Unmarshal(q.OptionsJSON, &opts); err == nil {
			for _, o := range opts {
				if strings.EqualFold(o.Key, selected) {
					score := o.Score
					if score == 0 && isCorrect {
						score = 5
					}
					return isCorrect, score
				}
			}
		}
		if isCorrect {
			return true, 5
		}
		return false, 0
	default:
		if isCorrect {
			return true, 1
		}
		return false, 0
	}
}
