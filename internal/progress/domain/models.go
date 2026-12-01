package domain

// Status biểu diễn trạng thái hoàn thành của một bài học.
type Status string

const (
	StatusUnstarted   Status = "unstarted"
	StatusAttempted   Status = "attempted"
	StatusSolved      Status = "solved"
	StatusNeedsReview Status = "needs_review"
)

// Autonomy biểu diễn mức tự chủ khi giải bài DSA.
type Autonomy string

const (
	AutonomySolo      Autonomy = "solo"
	AutonomyLightHint Autonomy = "light_hint"
	AutonomyHeavyHint Autonomy = "heavy_hint"
	AutonomyPeeked    Autonomy = "peeked"
)

// ProblemProgress lưu tiến độ học và lịch ôn SRS cho một bài.
type ProblemProgress struct {
	Slug            string
	TrackID         string
	Status          Status
	AutonomyLevel   string
	NextReviewDate  string // YYYY-MM-DD theo múi giờ địa phương, rỗng nếu không SRS hoặc chưa giải
	LastSolvedAt    string // RFC3339 UTC
	ReflectionNote  string
	ComplexityTime  string
	ComplexitySpace string
	InterviewAC     bool
	EaseFactor      float64
	IntervalDays    int
	Repetitions     int
	HintsUsedLast   int
	UpdatedAt       string
}

// ActiveAttempt lưu telemetry bền vững trong lần giải hiện tại của bài.
type ActiveAttempt struct {
	Slug                  string
	MaxHintLevel          int
	PeekedSolution        bool
	PassedInAttempt       bool
	InterviewModeClean    bool
	PreSubmitProgressJSON string
	UpdatedAt             string
}

// SubmissionRecord lưu lịch sử mỗi lần chạy nộp bài.
type SubmissionRecord struct {
	ID            int64
	Slug          string
	Mode          string
	Passed        bool
	PassedCount   int
	TotalCount    int
	TLECount      int
	RuntimeMS     float64
	AllocBytes    uint64
	HintsUsed     int
	InterviewMode bool
	CreatedAt     string
}

// CodeDraft lưu bản nháp theo (slug, filename) cho các đơn vị cô lập (không dùng workspace_group).
type CodeDraft struct {
	Slug      string
	Filename  string
	Content   string
	UpdatedAt string
}

// UserPreferences lưu tùy chọn cá nhân của người dùng.
type UserPreferences struct {
	Theme          string
	VimMode        bool
	FontSize       int
	DailyReviewCap int
	SkipToolkit    bool
	UpdatedAt      string
}

// ReflectionInput là dữ liệu người dùng gửi ở bảng Chốt tư duy / Checkpoint.
type ReflectionInput struct {
	Autonomy        Autonomy
	ComplexityTime  string
	ComplexitySpace string
	Note            string
}
