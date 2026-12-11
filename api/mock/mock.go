// Package mock loads [MOCK] family data for local development and demos.
// Every name starts with [MOCK] so it can never be mistaken for real data.
package mock

import (
	"context"
	"fmt"
	"time"

	"github.com/tonynv/screenmeter/api/internal/game"
	"github.com/tonynv/screenmeter/api/store"
)

// Result tells the caller the ids it can use to sign in as each member.
type Result struct {
	FamilyID int64
	Members  map[string]int64
}

// Seed adds one [MOCK] family with a week of usage, limits, a dare and rewards.
// today is the last day of usage to create.
func Seed(ctx context.Context, s *store.Store, today time.Time) (Result, error) {
	res := Result{Members: map[string]int64{}}
	fid, err := s.CreateFamily(ctx, "[MOCK] The Rivera Family")
	if err != nil {
		return res, err
	}
	res.FamilyID = fid
	people := []store.Member{
		{Name: "[MOCK] Mom", Role: "parent", Avatar: "🦊"},
		{Name: "[MOCK] Dad", Role: "parent", Avatar: "🐻"},
		{Name: "[MOCK] Maya", Role: "kid", Avatar: "🐬"},
		{Name: "[MOCK] Leo", Role: "kid", Avatar: "🦖"},
	}
	ids := make([]int64, len(people))
	for i, p := range people {
		p.FamilyID = fid
		id, err := s.AddMember(ctx, p)
		if err != nil {
			return res, err
		}
		ids[i] = id
		res.Members[p.Name] = id
	}
	mom, dad, maya, leo := ids[0], ids[1], ids[2], ids[3]

	limits := []game.Limit{
		{SetBy: mom, AppliesTo: maya, Category: "Social", DailyMinutes: 60},
		{SetBy: dad, AppliesTo: leo, Category: "Games", DailyMinutes: 45},
		{SetBy: maya, AppliesTo: dad, Category: "Social", DailyMinutes: 45},
		{SetBy: leo, AppliesTo: mom, Category: "Social", DailyMinutes: 30},
	}
	for _, l := range limits {
		l.FamilyID = fid
		if _, err := s.UpsertLimit(ctx, l); err != nil {
			return res, err
		}
	}

	// Usage for each day of this week up to today, in 15-minute steps.
	pattern := map[int64][]int{
		maya: {45, 75, 60, 30, 45, 90, 60},
		leo:  {30, 45, 60, 45, 30, 15, 45},
		dad:  {60, 30, 45, 45, 75, 30, 30},
		mom:  {15, 30, 45, 15, 30, 30, 15},
	}
	cat := map[int64]string{maya: "Social", leo: "Games", dad: "Social", mom: "Social"}
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	start := game.WeekStart(today)
	for d := start; !d.After(today); d = d.AddDate(0, 0, 1) {
		i := int(d.Sub(start).Hours() / 24)
		day := d.Format("2006-01-02")
		for mid, mins := range pattern {
			if err := s.RecordUsage(ctx, mid, day, cat[mid], mins[i%len(mins)]); err != nil {
				return res, err
			}
		}
		// Score finished days only.
		if d.Before(today) {
			ls, err := s.ListLimits(ctx, fid)
			if err != nil {
				return res, err
			}
			for _, l := range ls {
				used, err := s.UsageFor(ctx, l.AppliesTo, day, l.Category)
				if err != nil {
					return res, err
				}
				if game.KeptLimit(l, used) {
					if _, err := s.AwardPoints(ctx, l.AppliesTo, day, game.DailyLimitPoints, "Kept "+l.Category+" limit", fmt.Sprintf("limit:%d:%s", l.ID, day)); err != nil {
						return res, err
					}
				}
			}
		}
	}

	dare := game.Dare{FamilyID: fid, FromMember: maya, ToMember: dad, Title: "[MOCK] No phone at dinner", Category: "Social", DailyMinute: 30, Days: 3, Points: 25, StartsOn: today.AddDate(0, 0, 1).Format("2006-01-02")}
	if _, err := s.CreateDare(ctx, dare); err != nil {
		return res, err
	}
	for _, rw := range []store.Reward{
		{Title: "[MOCK] Ice cream trip", Cost: 50},
		{Title: "[MOCK] Pick the movie", Cost: 30},
		{Title: "[MOCK] Stay up 30 min late", Cost: 80},
	} {
		rw.FamilyID, rw.CreatedBy = fid, mom
		if _, err := s.CreateReward(ctx, rw); err != nil {
			return res, err
		}
	}
	return res, nil
}
