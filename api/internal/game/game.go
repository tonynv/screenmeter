// Package game holds the Screen Meter scoring rules.
//
// Usage arrives in 15-minute steps, because the Screen Time APIs only tell an
// app when a threshold is crossed, not the exact minutes used. A member who
// ends the day at or under a limit earns DailyLimitPoints for that limit.
package game

import (
	"errors"
	"time"
)

// DailyLimitPoints is what a member earns for each limit kept in one day.
const DailyLimitPoints = 10

// StepMinutes is the size of one usage step reported by the device.
const StepMinutes = 15

// Limit is a daily cap one family member sets for another.
type Limit struct {
	ID           int64  `json:"id"`
	FamilyID     int64  `json:"family_id"`
	SetBy        int64  `json:"set_by"`
	AppliesTo    int64  `json:"applies_to"`
	Category     string `json:"category"`
	DailyMinutes int    `json:"daily_minutes"`
}

// Validate checks a limit before it is saved.
func (l Limit) Validate() error {
	switch {
	case l.AppliesTo == 0 || l.SetBy == 0:
		return errors.New("set_by and applies_to are required")
	case l.Category == "":
		return errors.New("category is required")
	case l.DailyMinutes < StepMinutes || l.DailyMinutes > 24*60:
		return errors.New("daily_minutes must be between 15 and 1440")
	case l.DailyMinutes%StepMinutes != 0:
		return errors.New("daily_minutes must be a multiple of 15")
	}
	return nil
}

// KeptLimit reports whether usage for the day stayed within the limit.
func KeptLimit(l Limit, usedMinutes int) bool {
	return usedMinutes <= l.DailyMinutes
}

// RoundToStep rounds reported minutes down to a whole step, so the server
// never trusts more precision than the device can actually give.
func RoundToStep(minutes int) int {
	if minutes < 0 {
		return 0
	}
	return minutes - minutes%StepMinutes
}

// WeekStart returns the Monday (local date) that starts the week holding t.
func WeekStart(t time.Time) time.Time {
	d := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC)
	offset := (int(d.Weekday()) + 6) % 7 // Monday = 0
	return d.AddDate(0, 0, -offset)
}

// Dare statuses.
const (
	DareProposed = "proposed"
	DareAccepted = "accepted"
	DareDeclined = "declined"
	DareWon      = "won"
	DareLost     = "lost"
)

// Dare is a challenge one member sends another: stay under a category
// limit for a number of days to win points. Points come only from the
// app's own score, never from money, so dares are not wagers.
type Dare struct {
	ID          int64  `json:"id"`
	FamilyID    int64  `json:"family_id"`
	FromMember  int64  `json:"from_member"`
	ToMember    int64  `json:"to_member"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	DailyMinute int    `json:"daily_minutes"`
	Days        int    `json:"days"`
	Points      int    `json:"points"`
	Status      string `json:"status"`
	StartsOn    string `json:"starts_on"`
}

// Validate checks a new dare.
func (d Dare) Validate() error {
	switch {
	case d.FromMember == 0 || d.ToMember == 0:
		return errors.New("from_member and to_member are required")
	case d.FromMember == d.ToMember:
		return errors.New("a dare goes to someone else")
	case d.Title == "" || d.Category == "":
		return errors.New("title and category are required")
	case d.Days < 1 || d.Days > 7:
		return errors.New("days must be 1 to 7")
	case d.Points < 5 || d.Points > 100:
		return errors.New("points must be 5 to 100")
	case d.DailyMinute < StepMinutes:
		return errors.New("daily_minutes must be at least 15")
	}
	return nil
}

// CanMove reports whether a dare may go from one status to another.
func CanMove(from, to string) bool {
	switch from {
	case DareProposed:
		return to == DareAccepted || to == DareDeclined
	case DareAccepted:
		return to == DareWon || to == DareLost
	}
	return false
}

// Redemption statuses. A parent approves a reward; anything with money,
// such as an Apple Cash allowance, happens outside the app.
const (
	RedeemRequested = "requested"
	RedeemApproved  = "approved"
	RedeemDenied    = "denied"
)
