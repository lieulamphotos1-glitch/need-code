package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"needcode/internal/progress/domain"
)

// Repository lưu trữ dữ liệu progress trên SQLite.
type Repository struct {
	db *sql.DB
}

// NewRepository khởi tạo SQLite repository cho progress.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func scanProgress(scanner interface{ Scan(dest ...any) error }) (domain.ProblemProgress, error) {
	var p domain.ProblemProgress
	var status string
	var interviewAC int
	err := scanner.Scan(
		&p.Slug, &p.TrackID, &status, &p.AutonomyLevel, &p.NextReviewDate, &p.LastSolvedAt,
		&p.ReflectionNote, &p.ComplexityTime, &p.ComplexitySpace, &interviewAC,
		&p.EaseFactor, &p.IntervalDays, &p.Repetitions, &p.HintsUsedLast, &p.UpdatedAt,
	)
	p.Status = domain.Status(status)
	p.InterviewAC = interviewAC != 0
	return p, err
}

func (r *Repository) GetProgress(ctx context.Context, slug string) (domain.ProblemProgress, bool, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT slug, track_id, status, autonomy_level, next_review_date, last_solved_at,
		       reflection_note, complexity_time, complexity_space, interview_ac,
		       ease_factor, interval_days, repetitions, hints_used_last, updated_at
		FROM problem_progress WHERE slug = ?`, slug)
	p, err := scanProgress(row)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ProblemProgress{}, false, nil
	}
	if err != nil {
		return domain.ProblemProgress{}, false, err
	}
	return p, true, nil
}

func (r *Repository) ListAllProgress(ctx context.Context) ([]domain.ProblemProgress, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT slug, track_id, status, autonomy_level, next_review_date, last_solved_at,
		       reflection_note, complexity_time, complexity_space, interview_ac,
		       ease_factor, interval_days, repetitions, hints_used_last, updated_at
		FROM problem_progress ORDER BY slug`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.ProblemProgress
	for rows.Next() {
		p, err := scanProgress(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// ListDueReviews lọc nghiêm ngặt next_review_date <> '' để không bao giờ trộn bài không SRS hoặc chưa giải.
func (r *Repository) ListDueReviews(ctx context.Context, todayLocal string) ([]domain.ProblemProgress, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT slug, track_id, status, autonomy_level, next_review_date, last_solved_at,
		       reflection_note, complexity_time, complexity_space, interview_ac,
		       ease_factor, interval_days, repetitions, hints_used_last, updated_at
		FROM problem_progress
		WHERE status IN ('solved', 'needs_review')
		  AND next_review_date <> ''
		  AND next_review_date <= ?
		ORDER BY CASE WHEN status = 'needs_review' THEN 0 ELSE 1 END, next_review_date ASC, slug ASC`, todayLocal)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.ProblemProgress
	for rows.Next() {
		p, err := scanProgress(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *Repository) UpsertProgress(ctx context.Context, p domain.ProblemProgress) error {
	if p.Status == "" {
		p.Status = domain.StatusUnstarted
	}
	if p.EaseFactor == 0 {
		p.EaseFactor = 2.5
	}
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO problem_progress (
			slug, track_id, status, autonomy_level, next_review_date, last_solved_at,
			reflection_note, complexity_time, complexity_space, interview_ac,
			ease_factor, interval_days, repetitions, hints_used_last, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(slug) DO UPDATE SET
			track_id = excluded.track_id,
			status = excluded.status,
			autonomy_level = excluded.autonomy_level,
			next_review_date = excluded.next_review_date,
			last_solved_at = excluded.last_solved_at,
			reflection_note = excluded.reflection_note,
			complexity_time = excluded.complexity_time,
			complexity_space = excluded.complexity_space,
			interview_ac = excluded.interview_ac,
			ease_factor = excluded.ease_factor,
			interval_days = excluded.interval_days,
			repetitions = excluded.repetitions,
			hints_used_last = excluded.hints_used_last,
			updated_at = excluded.updated_at`,
		p.Slug, p.TrackID, string(p.Status), p.AutonomyLevel, p.NextReviewDate, p.LastSolvedAt,
		p.ReflectionNote, p.ComplexityTime, p.ComplexitySpace, boolToInt(p.InterviewAC),
		p.EaseFactor, p.IntervalDays, p.Repetitions, p.HintsUsedLast, p.UpdatedAt,
	)
	return err
}

func (r *Repository) GetActiveAttempt(ctx context.Context, slug string) (domain.ActiveAttempt, bool, error) {
	var a domain.ActiveAttempt
	var peeked, passed, clean int
	err := r.db.QueryRowContext(ctx, `
		SELECT slug, max_hint_level, peeked_solution, passed_in_attempt, interview_mode_clean,
		       pre_submit_progress_json, updated_at
		FROM active_attempts WHERE slug = ?`, slug).Scan(
		&a.Slug, &a.MaxHintLevel, &peeked, &passed, &clean, &a.PreSubmitProgressJSON, &a.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.ActiveAttempt{}, false, nil
	}
	if err != nil {
		return domain.ActiveAttempt{}, false, err
	}
	a.PeekedSolution = peeked != 0
	a.PassedInAttempt = passed != 0
	a.InterviewModeClean = clean != 0
	return a, true, nil
}

func (r *Repository) UpsertActiveAttempt(ctx context.Context, a domain.ActiveAttempt) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO active_attempts (
			slug, max_hint_level, peeked_solution, passed_in_attempt, interview_mode_clean,
			pre_submit_progress_json, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(slug) DO UPDATE SET
			max_hint_level = excluded.max_hint_level,
			peeked_solution = excluded.peeked_solution,
			passed_in_attempt = excluded.passed_in_attempt,
			interview_mode_clean = excluded.interview_mode_clean,
			pre_submit_progress_json = excluded.pre_submit_progress_json,
			updated_at = excluded.updated_at`,
		a.Slug, a.MaxHintLevel, boolToInt(a.PeekedSolution), boolToInt(a.PassedInAttempt),
		boolToInt(a.InterviewModeClean), a.PreSubmitProgressJSON, a.UpdatedAt,
	)
	return err
}

func (r *Repository) DeleteActiveAttempt(ctx context.Context, slug string) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM active_attempts WHERE slug = ?`, slug)
	return err
}

func (r *Repository) InsertSubmission(ctx context.Context, sub domain.SubmissionRecord) (int64, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO submissions (
			slug, mode, passed, passed_count, total_count, tle_count,
			runtime_ms, alloc_bytes, hints_used, interview_mode, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		sub.Slug, sub.Mode, boolToInt(sub.Passed), sub.PassedCount, sub.TotalCount, sub.TLECount,
		sub.RuntimeMS, int64(sub.AllocBytes), sub.HintsUsed, boolToInt(sub.InterviewMode), sub.CreatedAt,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (r *Repository) ListSubmissions(ctx context.Context, slug string, limit int) ([]domain.SubmissionRecord, error) {
	if limit <= 0 {
		limit = 20
	}
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, slug, mode, passed, passed_count, total_count, tle_count,
		       runtime_ms, alloc_bytes, hints_used, interview_mode, created_at
		FROM submissions WHERE slug = ? ORDER BY id DESC LIMIT ?`, slug, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.SubmissionRecord
	for rows.Next() {
		var s domain.SubmissionRecord
		var passed, interview int
		var alloc int64
		if err := rows.Scan(
			&s.ID, &s.Slug, &s.Mode, &passed, &s.PassedCount, &s.TotalCount, &s.TLECount,
			&s.RuntimeMS, &alloc, &s.HintsUsed, &interview, &s.CreatedAt,
		); err != nil {
			return nil, err
		}
		s.Passed = passed != 0
		s.InterviewMode = interview != 0
		if alloc > 0 {
			s.AllocBytes = uint64(alloc)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *Repository) GetDrafts(ctx context.Context, slug string) ([]domain.CodeDraft, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT slug, filename, content, updated_at
		FROM code_drafts WHERE slug = ? ORDER BY filename`, slug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.CodeDraft
	for rows.Next() {
		var d domain.CodeDraft
		if err := rows.Scan(&d.Slug, &d.Filename, &d.Content, &d.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *Repository) SaveDrafts(ctx context.Context, slug string, drafts []domain.CodeDraft) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	for _, d := range drafts {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO code_drafts (slug, filename, content, updated_at)
			VALUES (?, ?, ?, ?)
			ON CONFLICT(slug, filename) DO UPDATE SET
				content = excluded.content,
				updated_at = excluded.updated_at`,
			slug, d.Filename, d.Content, d.UpdatedAt,
		); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

func (r *Repository) GetPreferences(ctx context.Context) (domain.UserPreferences, error) {
	var p domain.UserPreferences
	var vim, skip int
	err := r.db.QueryRowContext(ctx, `
		SELECT theme, vim_mode, font_size, daily_review_cap, skip_toolkit, updated_at
		FROM user_preferences WHERE id = 1`).Scan(
		&p.Theme, &vim, &p.FontSize, &p.DailyReviewCap, &skip, &p.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.UserPreferences{
			Theme:          "dark",
			VimMode:        false,
			FontSize:       14,
			DailyReviewCap: 3,
			SkipToolkit:    false,
			UpdatedAt:      time.Now().UTC().Format(time.RFC3339),
		}, nil
	}
	if err != nil {
		return domain.UserPreferences{}, err
	}
	p.VimMode = vim != 0
	p.SkipToolkit = skip != 0
	return p, nil
}

func (r *Repository) SavePreferences(ctx context.Context, prefs domain.UserPreferences) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO user_preferences (id, theme, vim_mode, font_size, daily_review_cap, skip_toolkit, updated_at)
		VALUES (1, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			theme = excluded.theme,
			vim_mode = excluded.vim_mode,
			font_size = excluded.font_size,
			daily_review_cap = excluded.daily_review_cap,
			skip_toolkit = excluded.skip_toolkit,
			updated_at = excluded.updated_at`,
		prefs.Theme, boolToInt(prefs.VimMode), prefs.FontSize, prefs.DailyReviewCap, boolToInt(prefs.SkipToolkit), prefs.UpdatedAt,
	)
	return err
}
