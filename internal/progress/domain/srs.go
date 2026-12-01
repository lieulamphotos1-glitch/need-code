package domain

import (
	"math"
	"time"
)

const (
	defaultEase = 2.5
	minEase     = 1.3
	maxEase     = 3.0
	maxInterval = 180
)

func autonomyRank(a Autonomy) int {
	switch a {
	case AutonomySolo:
		return 3
	case AutonomyLightHint:
		return 2
	case AutonomyHeavyHint:
		return 1
	case AutonomyPeeked:
		return 0
	default:
		return -1
	}
}

// SuggestAutonomy suy ra mức tự chủ tối đa hợp lệ từ telemetry thực tế của lần giải.
func SuggestAutonomy(attempt ActiveAttempt) Autonomy {
	if attempt.PeekedSolution {
		return AutonomyPeeked
	}
	if attempt.MaxHintLevel >= 3 {
		return AutonomyHeavyHint
	}
	if attempt.MaxHintLevel >= 1 {
		return AutonomyLightHint
	}
	return AutonomySolo
}

// ClampAutonomy chỉ cho phép giữ nguyên hoặc hạ thấp mức tự chủ, tuyệt đối không nâng vượt telemetry server.
func ClampAutonomy(requested, maxAllowed Autonomy) Autonomy {
	reqRank := autonomyRank(requested)
	maxRank := autonomyRank(maxAllowed)
	if maxRank < 0 {
		maxAllowed = AutonomySolo
		maxRank = 3
	}
	if reqRank < 0 || reqRank > maxRank {
		return maxAllowed
	}
	return requested
}

func addDays(dateStr string, days int) string {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return dateStr
	}
	return t.AddDate(0, 0, days).Format("2006-01-02")
}

// ComputeNextReview tính lịch ôn SRS chính xác theo Spec v4.1 Mục 5.1.
func ComputeNextReview(prev ProblemProgress, autonomy Autonomy, interviewClean bool, todayLocal string, nowUTC time.Time) ProblemProgress {
	next := prev
	ease := prev.EaseFactor
	if ease < minEase {
		ease = defaultEase
	}
	next.EaseFactor = ease
	next.AutonomyLevel = string(autonomy)
	next.LastSolvedAt = nowUTC.UTC().Format(time.RFC3339)
	next.UpdatedAt = next.LastSolvedAt
	if interviewClean {
		next.InterviewAC = true
	}

	earlyResolve := prev.NextReviewDate != "" && todayLocal < prev.NextReviewDate
	if earlyResolve && (autonomy == AutonomySolo || autonomy == AutonomyLightHint) {
		// Làm lại sớm với solo/light_hint: giữ nguyên lịch ôn cũ; nếu đang needs_review thì thoát sang solved.
		if next.Status == StatusNeedsReview || next.Status == "" || next.Status == StatusUnstarted || next.Status == StatusAttempted {
			next.Status = StatusSolved
		}
		return next
	}

	switch autonomy {
	case AutonomyPeeked:
		next.Status = StatusNeedsReview
		next.Repetitions = 0
		next.IntervalDays = 1
		next.EaseFactor = math.Max(minEase, ease-0.20)
		next.NextReviewDate = addDays(todayLocal, 1)

	case AutonomyHeavyHint:
		next.Status = StatusNeedsReview
		next.Repetitions = 0
		interval := 1
		if prev.IntervalDays > 0 {
			interval = int(math.Round(float64(prev.IntervalDays) * 0.5))
			if interval < 1 {
				interval = 1
			}
			if interval > 3 {
				interval = 3
			}
		}
		next.IntervalDays = interval
		next.EaseFactor = math.Max(minEase, ease-0.15)
		next.NextReviewDate = addDays(todayLocal, interval)

	case AutonomyLightHint:
		next.Status = StatusSolved
		var interval int
		switch prev.Repetitions {
		case 0:
			interval = 1
		case 1:
			interval = 3
		default:
			mult := math.Max(1.2, ease*0.85)
			interval = int(math.Round(float64(prev.IntervalDays) * mult))
			if interval < prev.IntervalDays+1 {
				interval = prev.IntervalDays + 1
			}
			if interval > maxInterval {
				interval = maxInterval
			}
		}
		next.Repetitions = prev.Repetitions + 1
		next.IntervalDays = interval
		next.EaseFactor = ease
		next.NextReviewDate = addDays(todayLocal, interval)

	default: // AutonomySolo
		next.AutonomyLevel = string(AutonomySolo)
		next.Status = StatusSolved
		var interval int
		switch prev.Repetitions {
		case 0:
			interval = 2
		case 1:
			interval = 5
		default:
			interval = int(math.Round(float64(prev.IntervalDays) * ease))
			if interval < prev.IntervalDays+1 {
				interval = prev.IntervalDays + 1
			}
			if interval > maxInterval {
				interval = maxInterval
			}
		}
		next.Repetitions = prev.Repetitions + 1
		next.IntervalDays = interval
		next.EaseFactor = math.Min(maxEase, ease+0.10)
		next.NextReviewDate = addDays(todayLocal, interval)
	}

	return next
}
