package ports

import (
	"context"

	"needcode/internal/progress/domain"
)

// Repository trừu tượng hóa lưu trữ tiến độ, lượt thử, bản nháp, lịch sử nộp và tùy chọn người dùng.
type Repository interface {
	GetProgress(ctx context.Context, slug string) (domain.ProblemProgress, bool, error)
	ListAllProgress(ctx context.Context) ([]domain.ProblemProgress, error)
	ListDueReviews(ctx context.Context, todayLocal string) ([]domain.ProblemProgress, error)
	UpsertProgress(ctx context.Context, p domain.ProblemProgress) error

	GetActiveAttempt(ctx context.Context, slug string) (domain.ActiveAttempt, bool, error)
	UpsertActiveAttempt(ctx context.Context, a domain.ActiveAttempt) error
	DeleteActiveAttempt(ctx context.Context, slug string) error

	InsertSubmission(ctx context.Context, sub domain.SubmissionRecord) (int64, error)
	ListSubmissions(ctx context.Context, slug string, limit int) ([]domain.SubmissionRecord, error)

	GetDrafts(ctx context.Context, slug string) ([]domain.CodeDraft, error)
	SaveDrafts(ctx context.Context, slug string, drafts []domain.CodeDraft) error

	GetPreferences(ctx context.Context) (domain.UserPreferences, error)
	SavePreferences(ctx context.Context, prefs domain.UserPreferences) error
}
