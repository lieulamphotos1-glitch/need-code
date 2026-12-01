package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"time"

	"needcode/internal/progress/domain"
	"needcode/internal/progress/ports"
)

// ErrNotPassed trả về khi người dùng gửi /reflect trên bài SRS nhưng chưa vượt qua TestAll trong lượt thử hiện tại.
var ErrNotPassed = errors.New("bài chưa vượt qua TestAll trong lượt thử hiện tại")

// Service điều phối tiến độ, telemetry lượt thử, tự động lên lịch SRS và chốt tư duy.
type Service struct {
	repo  ports.Repository
	clock func() time.Time
	loc   *time.Location
}

// NewService khởi tạo progress Service với đồng hồ và múi giờ địa phương (mặc định Asia/Ho_Chi_Minh).
func NewService(repo ports.Repository, clock func() time.Time, loc *time.Location) *Service {
	if clock == nil {
		clock = time.Now
	}
	if loc == nil {
		loaded, err := time.LoadLocation("Asia/Ho_Chi_Minh")
		if err == nil {
			loc = loaded
		} else {
			loc = time.Local
		}
	}
	return &Service{repo: repo, clock: clock, loc: loc}
}

// TodayLocal trả về chuỗi ngày địa phương YYYY-MM-DD dùng cho lịch ôn SRS.
func (s *Service) TodayLocal() string {
	return s.clock().In(s.loc).Format("2006-01-02")
}

func (s *Service) defaultProgress(slug, trackID string) domain.ProblemProgress {
	return domain.ProblemProgress{
		Slug:       slug,
		TrackID:    trackID,
		Status:     domain.StatusUnstarted,
		EaseFactor: 2.5,
	}
}

func (s *Service) GetProgress(ctx context.Context, slug, trackID string) (domain.ProblemProgress, error) {
	p, ok, err := s.repo.GetProgress(ctx, slug)
	if err != nil {
		return domain.ProblemProgress{}, err
	}
	if !ok {
		return s.defaultProgress(slug, trackID), nil
	}
	return p, nil
}

func (s *Service) ListAllProgressMap(ctx context.Context) (map[string]domain.ProblemProgress, error) {
	list, err := s.repo.ListAllProgress(ctx)
	if err != nil {
		return nil, err
	}
	m := make(map[string]domain.ProblemProgress, len(list))
	for _, p := range list {
		m[p.Slug] = p
	}
	return m, nil
}

func (s *Service) GetActiveAttempt(ctx context.Context, slug string) (domain.ActiveAttempt, error) {
	a, ok, err := s.repo.GetActiveAttempt(ctx, slug)
	if err != nil {
		return domain.ActiveAttempt{}, err
	}
	if !ok {
		return domain.ActiveAttempt{Slug: slug}, nil
	}
	return a, nil
}

func (s *Service) UnlockHint(ctx context.Context, slug string, level int) (domain.ActiveAttempt, error) {
	att, err := s.GetActiveAttempt(ctx, slug)
	if err != nil {
		return domain.ActiveAttempt{}, err
	}
	if level > att.MaxHintLevel {
		att.MaxHintLevel = level
	}
	att.UpdatedAt = s.clock().UTC().Format(time.RFC3339)
	if err := s.repo.UpsertActiveAttempt(ctx, att); err != nil {
		return domain.ActiveAttempt{}, err
	}
	return att, nil
}

func (s *Service) UnlockSolution(ctx context.Context, slug string) (domain.ActiveAttempt, error) {
	att, err := s.GetActiveAttempt(ctx, slug)
	if err != nil {
		return domain.ActiveAttempt{}, err
	}
	// Chỉ tính peeked_solution nếu mở lời giải TRƯỚC khi pass TestAll.
	if !att.PassedInAttempt {
		att.PeekedSolution = true
	}
	att.UpdatedAt = s.clock().UTC().Format(time.RFC3339)
	if err := s.repo.UpsertActiveAttempt(ctx, att); err != nil {
		return domain.ActiveAttempt{}, err
	}
	return att, nil
}

func (s *Service) RecordSubmission(ctx context.Context, sub domain.SubmissionRecord, trackID string, srsEnabled bool) (domain.ActiveAttempt, domain.ProblemProgress, error) {
	now := s.clock().UTC()
	nowStr := now.Format(time.RFC3339)
	if sub.CreatedAt == "" {
		sub.CreatedAt = nowStr
	}

	att, err := s.GetActiveAttempt(ctx, sub.Slug)
	if err != nil {
		return domain.ActiveAttempt{}, domain.ProblemProgress{}, err
	}
	sub.HintsUsed = att.MaxHintLevel
	if _, err := s.repo.InsertSubmission(ctx, sub); err != nil {
		return domain.ActiveAttempt{}, domain.ProblemProgress{}, err
	}

	prog, err := s.GetProgress(ctx, sub.Slug, trackID)
	if err != nil {
		return domain.ActiveAttempt{}, domain.ProblemProgress{}, err
	}

	if sub.Mode != "submit" {
		return att, prog, nil
	}

	if !sub.Passed {
		if prog.Status == "" || prog.Status == domain.StatusUnstarted {
			prog.Status = domain.StatusAttempted
			prog.TrackID = trackID
			prog.UpdatedAt = nowStr
			if err := s.repo.UpsertProgress(ctx, prog); err != nil {
				return domain.ActiveAttempt{}, domain.ProblemProgress{}, err
			}
		}
		return att, prog, nil
	}

	// Nộp bài pass TestAll.
	if !srsEnabled {
		att.PassedInAttempt = true
		att.UpdatedAt = nowStr
		if err := s.repo.UpsertActiveAttempt(ctx, att); err != nil {
			return domain.ActiveAttempt{}, domain.ProblemProgress{}, err
		}
		prog.TrackID = trackID
		prog.Status = domain.StatusSolved
		prog.NextReviewDate = ""
		prog.LastSolvedAt = nowStr
		prog.UpdatedAt = nowStr
		if err := s.repo.UpsertProgress(ctx, prog); err != nil {
			return domain.ActiveAttempt{}, domain.ProblemProgress{}, err
		}
		return att, prog, nil
	}

	// Track có SRS: chụp trạng thái trước submit để /reflect có thể tính lại chính xác khi người dùng hạ mức tự chủ.
	preSubmit := prog
	if !att.PassedInAttempt {
		raw, _ := json.Marshal(prog)
		att.PreSubmitProgressJSON = string(raw)
	} else if att.PreSubmitProgressJSON != "" {
		_ = json.Unmarshal([]byte(att.PreSubmitProgressJSON), &preSubmit)
	}

	att.PassedInAttempt = true
	if sub.InterviewMode && att.MaxHintLevel == 0 && !att.PeekedSolution {
		att.InterviewModeClean = true
	}
	att.UpdatedAt = nowStr
	if err := s.repo.UpsertActiveAttempt(ctx, att); err != nil {
		return domain.ActiveAttempt{}, domain.ProblemProgress{}, err
	}

	// Áp luôn lịch SRS mặc định theo SuggestAutonomy để không bao giờ bỏ sót ôn tập nếu người dùng đóng bảng Chốt tư duy.
	suggested := domain.SuggestAutonomy(att)
	updated := domain.ComputeNextReview(preSubmit, suggested, att.InterviewModeClean, s.TodayLocal(), now)
	updated.TrackID = trackID
	updated.HintsUsedLast = att.MaxHintLevel
	if err := s.repo.UpsertProgress(ctx, updated); err != nil {
		return domain.ActiveAttempt{}, domain.ProblemProgress{}, err
	}
	return att, updated, nil
}

func (s *Service) Reflect(ctx context.Context, slug, trackID string, srsEnabled bool, input domain.ReflectionInput) (domain.ProblemProgress, error) {
	now := s.clock().UTC()
	nowStr := now.Format(time.RFC3339)

	att, err := s.GetActiveAttempt(ctx, slug)
	if err != nil {
		return domain.ProblemProgress{}, err
	}
	prog, err := s.GetProgress(ctx, slug, trackID)
	if err != nil {
		return domain.ProblemProgress{}, err
	}

	if !srsEnabled {
		prog.TrackID = trackID
		if att.PassedInAttempt {
			prog.Status = domain.StatusSolved
			if prog.LastSolvedAt == "" {
				prog.LastSolvedAt = nowStr
			}
		}
		prog.NextReviewDate = ""
		prog.ReflectionNote = input.Note
		if input.ComplexityTime != "" {
			prog.ComplexityTime = input.ComplexityTime
		}
		if input.ComplexitySpace != "" {
			prog.ComplexitySpace = input.ComplexitySpace
		}
		prog.UpdatedAt = nowStr
		if err := s.repo.UpsertProgress(ctx, prog); err != nil {
			return domain.ProblemProgress{}, err
		}
		_ = s.repo.DeleteActiveAttempt(ctx, slug)
		return prog, nil
	}

	if !att.PassedInAttempt {
		return domain.ProblemProgress{}, ErrNotPassed
	}

	maxAllowed := domain.SuggestAutonomy(att)
	effectiveAutonomy := domain.ClampAutonomy(input.Autonomy, maxAllowed)

	base := prog
	if att.PreSubmitProgressJSON != "" {
		var pre domain.ProblemProgress
		if err := json.Unmarshal([]byte(att.PreSubmitProgressJSON), &pre); err == nil && pre.Slug != "" {
			base = pre
		}
	}

	updated := domain.ComputeNextReview(base, effectiveAutonomy, att.InterviewModeClean, s.TodayLocal(), now)
	updated.TrackID = trackID
	updated.ReflectionNote = input.Note
	updated.ComplexityTime = input.ComplexityTime
	updated.ComplexitySpace = input.ComplexitySpace
	updated.HintsUsedLast = att.MaxHintLevel
	if err := s.repo.UpsertProgress(ctx, updated); err != nil {
		return domain.ProblemProgress{}, err
	}
	_ = s.repo.DeleteActiveAttempt(ctx, slug)
	return updated, nil
}

func frequencyPriority(freq string) int {
	switch freq {
	case "must-know":
		return 0
	case "high":
		return 1
	case "medium":
		return 2
	default:
		return 3
	}
}

// ListDueReviewsOrdered trả về danh sách bài đến hạn ôn theo đúng thứ tự Spec Phụ lục A.4:
// 1. needs_review trước solved -> 2. must-know > high > medium -> 3. next_review_date cũ nhất -> 4. slug.
func (s *Service) ListDueReviewsOrdered(ctx context.Context, freqBySlug map[string]string) ([]domain.ProblemProgress, error) {
	due, err := s.repo.ListDueReviews(ctx, s.TodayLocal())
	if err != nil {
		return nil, err
	}
	sort.Slice(due, func(i, j int) bool {
		ni := due[i].Status == domain.StatusNeedsReview
		nj := due[j].Status == domain.StatusNeedsReview
		if ni != nj {
			return ni
		}
		fi := frequencyPriority(freqBySlug[due[i].Slug])
		fj := frequencyPriority(freqBySlug[due[j].Slug])
		if fi != fj {
			return fi < fj
		}
		if due[i].NextReviewDate != due[j].NextReviewDate {
			return due[i].NextReviewDate < due[j].NextReviewDate
		}
		return due[i].Slug < due[j].Slug
	})
	return due, nil
}

func (s *Service) ListSubmissions(ctx context.Context, slug string, limit int) ([]domain.SubmissionRecord, error) {
	return s.repo.ListSubmissions(ctx, slug, limit)
}

func (s *Service) GetDrafts(ctx context.Context, slug string) ([]domain.CodeDraft, error) {
	return s.repo.GetDrafts(ctx, slug)
}

func (s *Service) SaveDrafts(ctx context.Context, slug string, drafts []domain.CodeDraft) (string, error) {
	nowStr := s.clock().UTC().Format(time.RFC3339)
	for i := range drafts {
		drafts[i].Slug = slug
		drafts[i].UpdatedAt = nowStr
	}
	if err := s.repo.SaveDrafts(ctx, slug, drafts); err != nil {
		return "", err
	}
	return nowStr, nil
}

func (s *Service) GetPreferences(ctx context.Context) (domain.UserPreferences, error) {
	return s.repo.GetPreferences(ctx)
}

func (s *Service) SavePreferences(ctx context.Context, prefs domain.UserPreferences) (domain.UserPreferences, error) {
	if prefs.Theme != "dark" && prefs.Theme != "light" {
		prefs.Theme = "dark"
	}
	if prefs.FontSize < 11 {
		prefs.FontSize = 11
	}
	if prefs.FontSize > 24 {
		prefs.FontSize = 24
	}
	if prefs.DailyReviewCap < 1 {
		prefs.DailyReviewCap = 3
	}
	if prefs.DailyReviewCap > 20 {
		prefs.DailyReviewCap = 20
	}
	prefs.UpdatedAt = s.clock().UTC().Format(time.RFC3339)
	if err := s.repo.SavePreferences(ctx, prefs); err != nil {
		return domain.UserPreferences{}, err
	}
	return prefs, nil
}
