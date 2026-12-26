// Package enrich is the deep-read worker: the queue of file versions whose settings
// have not been read, the per-printer daily budget, the counters, and the one
// question a download asks of the filesystem before it starts.
//
// Two files hold freeBytes because one of the four platforms this module ships for
// has no statfs: free_unix.go uses syscall.Statfs, free_windows.go uses
// syscall.GetDiskFreeSpaceEx, and both are standard library alone. A single-call
// version compiles everywhere except Windows, which is a platform module.yaml
// declares — so the four cross-builds are what prove this pair, not a review.
package enrich

import "time"

// The daily budget's bounds. enrich_gcode_daily_mb is clamped to these at config
// decode, with one log line naming the value given and the value used: 0 would stop
// the deep pass for ever without saying so, and 999999 would promise a budget the
// printer cannot serve in a month. Both are an operator's typo, and one clamp is the
// whole handling.
const (
	// MinDailyMB is the smallest budget, one megabyte a day.
	MinDailyMB = 1
	// MaxDailyMB is the largest, ten gibibytes a day.
	MaxDailyMB = 10240
	// DefaultDailyMB is module.yaml's default for enrich_gcode_daily_mb.
	DefaultDailyMB = 500
	// DayLayout is the key spent_today is stored under. It is a UTC date, so the
	// reset is one instant everywhere and /status can print the key in use rather
	// than leaving the boundary to be inferred.
	DayLayout = "2006-01-02"
)

// ClampDailyMB holds the operator's budget inside the two bounds and reports whether
// it had to. The caller logs one line when clamped is true.
func ClampDailyMB(mb int) (clampedTo int, wasClamped bool) {
	switch {
	case mb < MinDailyMB:
		return MinDailyMB, true
	case mb > MaxDailyMB:
		return MaxDailyMB, true
	default:
		return mb, false
	}
}

// DayKey is the UTC date a spend belongs to.
func DayKey(at time.Time) string {
	return at.UTC().Format(DayLayout)
}

// Budget is one printer's day: a megabyte allowance and the bytes already spent,
// keyed by UTC day.
//
// It is per printer because one printer must not starve another (FR-110): each
// enabled printer has its own queue and its own budget, and a printer that fails
// costs only its own day.
type Budget struct {
	// MB is the clamped daily allowance.
	MB int
	// Spent is the bytes spent, keyed by DayKey. A day older than the one being
	// asked about is dead weight the next write replaces.
	Spent map[string]int64
}

// NewBudget returns a budget of mb megabytes a day, clamped, with nothing spent.
func NewBudget(mb int) *Budget {
	clamped, _ := ClampDailyMB(mb)

	return &Budget{MB: clamped, Spent: map[string]int64{}}
}

// DailyBytes is the allowance in bytes.
func (b *Budget) DailyBytes() int64 {
	if b == nil {
		return 0
	}

	return int64(b.MB) * 1024 * 1024
}

// SpentOn is what the given day has already cost.
func (b *Budget) SpentOn(at time.Time) int64 {
	if b == nil || b.Spent == nil {
		return 0
	}

	return b.Spent[DayKey(at)]
}

// Remaining is how many bytes are left of the day's allowance, and never negative.
func (b *Budget) Remaining(at time.Time) int64 {
	left := b.DailyBytes() - b.SpentOn(at)
	if left < 0 {
		return 0
	}

	return left
}

// Spend records bytes against the day at falls in, replacing any other day's entry
// so the map holds one day rather than a history of them.
func (b *Budget) Spend(bytes int64, at time.Time) {
	if b == nil || bytes <= 0 {
		return
	}

	if b.Spent == nil {
		b.Spent = map[string]int64{}
	}

	day := DayKey(at)
	b.Spent = map[string]int64{day: b.Spent[day] + bytes}
}

// Fits reports whether a file of size bytes may start now: a file is started only
// when its own size fits what remains of that day's budget.
func (b *Budget) Fits(size int64, at time.Time) bool {
	if b == nil {
		return false
	}

	return size >= 0 && size <= b.Remaining(at)
}

// LargerThanADay reports whether a file can never be read at this budget, so its
// own page says so instead of promising a read that cannot happen (FR-83).
func (b *Budget) LargerThanADay(size int64) bool {
	if b == nil {
		return true
	}

	return size > b.DailyBytes()
}
