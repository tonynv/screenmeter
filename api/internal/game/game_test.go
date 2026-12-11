package game

import (
	"testing"
	"time"
)

func TestLimitValidate(t *testing.T) {
	ok := Limit{SetBy: 1, AppliesTo: 2, Category: "Games", DailyMinutes: 60}
	if err := ok.Validate(); err != nil {
		t.Fatalf("valid limit rejected: %v", err)
	}
	bad := []Limit{
		{SetBy: 1, AppliesTo: 2, Category: "Games", DailyMinutes: 10},
		{SetBy: 1, AppliesTo: 2, Category: "Games", DailyMinutes: 50},
		{SetBy: 1, AppliesTo: 2, DailyMinutes: 60},
		{AppliesTo: 2, Category: "Games", DailyMinutes: 60},
	}
	for i, l := range bad {
		if l.Validate() == nil {
			t.Errorf("case %d: expected error", i)
		}
	}
}

func TestKeptLimitAndRounding(t *testing.T) {
	l := Limit{DailyMinutes: 60}
	if !KeptLimit(l, 60) || KeptLimit(l, 75) {
		t.Fatal("KeptLimit boundary wrong")
	}
	if RoundToStep(44) != 30 || RoundToStep(-5) != 0 || RoundToStep(45) != 45 {
		t.Fatal("RoundToStep wrong")
	}
}

func TestWeekStart(t *testing.T) {
	// Thursday Dec 10 2026 -> Monday Dec 7 2026.
	got := WeekStart(time.Date(2026, 12, 10, 21, 0, 0, 0, time.UTC))
	if got.Format("2006-01-02") != "2026-12-07" {
		t.Fatalf("got %s", got.Format("2006-01-02"))
	}
	// Sunday belongs to the week that started the Monday before.
	got = WeekStart(time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC))
	if got.Format("2006-01-02") != "2026-12-07" {
		t.Fatalf("sunday: got %s", got.Format("2006-01-02"))
	}
}

func TestDareRules(t *testing.T) {
	d := Dare{FromMember: 1, ToMember: 2, Title: "No games after dinner", Category: "Games", DailyMinute: 30, Days: 3, Points: 20}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	d.ToMember = 1
	if d.Validate() == nil {
		t.Fatal("self dare allowed")
	}
	if !CanMove(DareProposed, DareAccepted) || CanMove(DareDeclined, DareAccepted) || CanMove(DareProposed, DareWon) {
		t.Fatal("status moves wrong")
	}
}
