package enrich

import (
	"testing"
	"time"
)

// TestClampDailyBudget is DSG-28: both ends are pinned, with the log line's own two
// numbers, because `0` would stop the deep pass for ever and `999999` would promise a
// budget the printer cannot serve in a month.
func TestClampDailyBudget(t *testing.T) {
	t.Parallel()

	cases := []struct {
		given     int
		want      int
		wasClampd bool
	}{
		{0, MinDailyMB, true},
		{-1, MinDailyMB, true},
		{MinDailyMB, MinDailyMB, false},
		{500, 500, false},
		{MaxDailyMB, MaxDailyMB, false},
		{999999, MaxDailyMB, true},
	}

	for _, held := range cases {
		got, clamped := ClampDailyMB(held.given)

		if got != held.want || clamped != held.wasClampd {
			t.Errorf("ClampDailyMB(%d) = %d, %v; want %d, %v", held.given, got, clamped, held.want, held.wasClampd)
		}
	}
}

// TestBudgetDayIsUTC is DSG-27: the key rolls at 00:00 UTC and nowhere else, so a printer
// on the other side of midnight resets at one instant everybody can name.
func TestBudgetDayIsUTC(t *testing.T) {
	t.Parallel()

	before := time.Date(2026, 12, 26, 23, 59, 59, 0, time.UTC)
	after := time.Date(2026, 12, 27, 0, 0, 1, 0, time.UTC)

	if got, want := DayKey(before), "2026-12-26"; got != want {
		t.Fatalf("DayKey = %q, want %q", got, want)
	}

	if got, want := DayKey(after), "2026-12-27"; got != want {
		t.Fatalf("DayKey = %q, want %q", got, want)
	}

	// The same instant in another zone is the same UTC day.
	zone := time.FixedZone("MST", -7*60*60)

	if got := DayKey(before.In(zone)); got != "2026-12-26" {
		t.Fatalf("DayKey in a local zone = %q, want the UTC date", got)
	}

	budget := NewBudget(1)

	budget.Spend(1024, before)

	if got := budget.SpentOn(before); got != 1024 {
		t.Fatalf("spent = %d, want 1024 on the 26th", got)
	}

	if got := budget.SpentOn(after); got != 0 {
		t.Fatalf("spent = %d on the 27th, want zero: the day rolled", got)
	}
}

// TestBudgetPerPrinterPerDay holds the arithmetic: a day's allowance, a spend that
// reduces it, and one map that holds the day the spend belongs to rather than a history.
func TestBudgetPerPrinterPerDay(t *testing.T) {
	t.Parallel()

	at := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	budget := NewBudget(500)

	if got := budget.DailyBytes(); got != 500*1024*1024 {
		t.Fatalf("daily bytes = %d", got)
	}

	if !budget.Fits(500*1024*1024, at) {
		t.Fatal("a file the size of the whole day does not fit")
	}

	if budget.Fits(500*1024*1024+1, at) {
		t.Fatal("a file larger than the day fits")
	}

	budget.Spend(300*1024*1024, at)

	if got := budget.Remaining(at); got != 200*1024*1024 {
		t.Fatalf("remaining = %d, want 200 MiB", got)
	}

	if budget.Fits(300*1024*1024, at) {
		t.Fatal("a file larger than what is left fits")
	}

	if !budget.Fits(200*1024*1024, at) {
		t.Fatal("a file the size of what is left does not fit")
	}
}

// TestBudgetNeverNegative holds Remaining to zero rather than a negative number, which is
// what a day whose budget was lowered after a spend would otherwise give a caller.
func TestBudgetNeverNegative(t *testing.T) {
	t.Parallel()

	at := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	budget := NewBudget(1)

	budget.Spend(4*1024*1024, at)

	if got := budget.Remaining(at); got != 0 {
		t.Fatalf("remaining = %d, want 0", got)
	}

	if budget.Fits(1, at) {
		t.Fatal("a spent-out day accepted a file")
	}
}

// TestFileLargerThanBudgetIsSkipped is FR-83: a file larger than a whole day's budget is
// skipped and its own page says so, rather than retried for ever.
func TestFileLargerThanBudgetIsSkipped(t *testing.T) {
	t.Parallel()

	budget := NewBudget(500)

	if !budget.LargerThanADay(691 * 1024 * 1024) {
		t.Fatal("the 690.8 MiB file fits a 500 MB day, and it is 1.4 days of it")
	}

	if budget.LargerThanADay(400 * 1024 * 1024) {
		t.Fatal("a 400 MB file is larger than a 500 MB day")
	}

	large := NewBudget(MaxDailyMB)
	if large.LargerThanADay(691 * 1024 * 1024) {
		t.Fatal("a 691 MiB file does not fit a 10 GiB day")
	}
}

// TestNewBudgetClamps is the one place the clamp reaches a running budget: an operator's
// 0 becomes the floor rather than a day that can never spend anything.
func TestNewBudgetClamps(t *testing.T) {
	t.Parallel()

	if got := NewBudget(0).MB; got != MinDailyMB {
		t.Fatalf("a budget of 0 became %d, want the floor %d", got, MinDailyMB)
	}

	if got := NewBudget(999999).MB; got != MaxDailyMB {
		t.Fatalf("a budget of 999999 became %d, want the ceiling %d", got, MaxDailyMB)
	}

	if got := NewBudget(250).MB; got != 250 {
		t.Fatalf("a budget inside the bounds became %d", got)
	}
}
