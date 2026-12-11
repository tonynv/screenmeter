// Package store keeps Screen Meter data in SQLite. SQLite runs locally with
// no setup, and the same SQL moves to Cloudflare D1 later.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/tonynv/screenmeter/api/internal/game"
	_ "modernc.org/sqlite"
)

// ErrNotFound is returned when a row does not exist.
var ErrNotFound = errors.New("not found")

// Store wraps the database.
type Store struct{ db *sql.DB }

const schema = `
PRAGMA foreign_keys = ON;
CREATE TABLE IF NOT EXISTS families (
  id INTEGER PRIMARY KEY, name TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS members (
  id INTEGER PRIMARY KEY, family_id INTEGER NOT NULL REFERENCES families(id) ON DELETE CASCADE,
  name TEXT NOT NULL, role TEXT NOT NULL CHECK (role IN ('parent','kid')), avatar TEXT NOT NULL DEFAULT '');
CREATE TABLE IF NOT EXISTS limits (
  id INTEGER PRIMARY KEY, family_id INTEGER NOT NULL REFERENCES families(id) ON DELETE CASCADE,
  set_by INTEGER NOT NULL REFERENCES members(id), applies_to INTEGER NOT NULL REFERENCES members(id),
  category TEXT NOT NULL, daily_minutes INTEGER NOT NULL,
  UNIQUE (applies_to, category));
CREATE TABLE IF NOT EXISTS usage (
  member_id INTEGER NOT NULL REFERENCES members(id) ON DELETE CASCADE,
  day TEXT NOT NULL, category TEXT NOT NULL, minutes INTEGER NOT NULL,
  PRIMARY KEY (member_id, day, category));
CREATE TABLE IF NOT EXISTS points (
  id INTEGER PRIMARY KEY, member_id INTEGER NOT NULL REFERENCES members(id) ON DELETE CASCADE,
  day TEXT NOT NULL, amount INTEGER NOT NULL, reason TEXT NOT NULL, ref TEXT NOT NULL,
  UNIQUE (member_id, ref));
CREATE TABLE IF NOT EXISTS dares (
  id INTEGER PRIMARY KEY, family_id INTEGER NOT NULL REFERENCES families(id) ON DELETE CASCADE,
  from_member INTEGER NOT NULL REFERENCES members(id), to_member INTEGER NOT NULL REFERENCES members(id),
  title TEXT NOT NULL, category TEXT NOT NULL, daily_minutes INTEGER NOT NULL,
  days INTEGER NOT NULL, points INTEGER NOT NULL, status TEXT NOT NULL, starts_on TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS rewards (
  id INTEGER PRIMARY KEY, family_id INTEGER NOT NULL REFERENCES families(id) ON DELETE CASCADE,
  title TEXT NOT NULL, cost INTEGER NOT NULL, created_by INTEGER NOT NULL REFERENCES members(id));
CREATE TABLE IF NOT EXISTS redemptions (
  id INTEGER PRIMARY KEY, reward_id INTEGER NOT NULL REFERENCES rewards(id) ON DELETE CASCADE,
  member_id INTEGER NOT NULL REFERENCES members(id), status TEXT NOT NULL,
  decided_by INTEGER REFERENCES members(id), created_at TEXT NOT NULL);
`

// Open opens (and creates) the database at path. Use ":memory:" in tests.
func Open(path string) (*Store, error) {
	dsn := path
	if path != ":memory:" {
		dsn = "file:" + path + "?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)"
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite is happiest with one writer.
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("schema: %w", err)
	}
	return &Store{db: db}, nil
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// Member is one person in a family.
type Member struct {
	ID       int64  `json:"id"`
	FamilyID int64  `json:"family_id"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Avatar   string `json:"avatar"`
}

// Family is a family with its members.
type Family struct {
	ID      int64    `json:"id"`
	Name    string   `json:"name"`
	Members []Member `json:"members"`
}

// CreateFamily adds a family.
func (s *Store) CreateFamily(ctx context.Context, name string) (int64, error) {
	r, err := s.db.ExecContext(ctx, `INSERT INTO families(name) VALUES(?)`, name)
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}

// AddMember adds a member to a family.
func (s *Store) AddMember(ctx context.Context, m Member) (int64, error) {
	r, err := s.db.ExecContext(ctx, `INSERT INTO members(family_id,name,role,avatar) VALUES(?,?,?,?)`,
		m.FamilyID, m.Name, m.Role, m.Avatar)
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}

// GetFamily returns a family and its members.
func (s *Store) GetFamily(ctx context.Context, id int64) (Family, error) {
	var f Family
	err := s.db.QueryRowContext(ctx, `SELECT id,name FROM families WHERE id=?`, id).Scan(&f.ID, &f.Name)
	if errors.Is(err, sql.ErrNoRows) {
		return f, ErrNotFound
	}
	if err != nil {
		return f, err
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id,family_id,name,role,avatar FROM members WHERE family_id=? ORDER BY id`, id)
	if err != nil {
		return f, err
	}
	defer rows.Close()
	f.Members = []Member{}
	for rows.Next() {
		var m Member
		if err := rows.Scan(&m.ID, &m.FamilyID, &m.Name, &m.Role, &m.Avatar); err != nil {
			return f, err
		}
		f.Members = append(f.Members, m)
	}
	return f, rows.Err()
}

// GetMember returns one member.
func (s *Store) GetMember(ctx context.Context, id int64) (Member, error) {
	var m Member
	err := s.db.QueryRowContext(ctx, `SELECT id,family_id,name,role,avatar FROM members WHERE id=?`, id).
		Scan(&m.ID, &m.FamilyID, &m.Name, &m.Role, &m.Avatar)
	if errors.Is(err, sql.ErrNoRows) {
		return m, ErrNotFound
	}
	return m, err
}

// UpsertLimit creates or replaces the limit on a member for a category.
func (s *Store) UpsertLimit(ctx context.Context, l game.Limit) (int64, error) {
	_, err := s.db.ExecContext(ctx, `INSERT INTO limits(family_id,set_by,applies_to,category,daily_minutes)
		VALUES(?,?,?,?,?) ON CONFLICT(applies_to,category) DO UPDATE SET set_by=excluded.set_by, daily_minutes=excluded.daily_minutes`,
		l.FamilyID, l.SetBy, l.AppliesTo, l.Category, l.DailyMinutes)
	if err != nil {
		return 0, err
	}
	var id int64
	err = s.db.QueryRowContext(ctx, `SELECT id FROM limits WHERE applies_to=? AND category=?`, l.AppliesTo, l.Category).Scan(&id)
	return id, err
}

// ListLimits returns a family's limits.
func (s *Store) ListLimits(ctx context.Context, familyID int64) ([]game.Limit, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,family_id,set_by,applies_to,category,daily_minutes FROM limits WHERE family_id=? ORDER BY applies_to,category`, familyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []game.Limit{}
	for rows.Next() {
		var l game.Limit
		if err := rows.Scan(&l.ID, &l.FamilyID, &l.SetBy, &l.AppliesTo, &l.Category, &l.DailyMinutes); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// RecordUsage stores usage for a member's day and category. Devices report
// each threshold as it is crossed, so the highest value seen wins.
func (s *Store) RecordUsage(ctx context.Context, memberID int64, day, category string, minutes int) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO usage(member_id,day,category,minutes) VALUES(?,?,?,?)
		ON CONFLICT(member_id,day,category) DO UPDATE SET minutes=MAX(minutes,excluded.minutes)`,
		memberID, day, category, game.RoundToStep(minutes))
	return err
}

// UsageFor returns a member's minutes for a day and category.
func (s *Store) UsageFor(ctx context.Context, memberID int64, day, category string) (int, error) {
	var m int
	err := s.db.QueryRowContext(ctx, `SELECT minutes FROM usage WHERE member_id=? AND day=? AND category=?`, memberID, day, category).Scan(&m)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return m, err
}

// UsageRow is one day of usage in one category.
type UsageRow struct {
	MemberID int64  `json:"member_id"`
	Day      string `json:"day"`
	Category string `json:"category"`
	Minutes  int    `json:"minutes"`
}

// UsageForDay returns every member's usage in a family for a day.
func (s *Store) UsageForDay(ctx context.Context, familyID int64, day string) ([]UsageRow, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT u.member_id,u.day,u.category,u.minutes FROM usage u
		JOIN members m ON m.id=u.member_id WHERE m.family_id=? AND u.day=? ORDER BY u.member_id,u.category`, familyID, day)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []UsageRow{}
	for rows.Next() {
		var u UsageRow
		if err := rows.Scan(&u.MemberID, &u.Day, &u.Category, &u.Minutes); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// AwardPoints adds points once per (member, ref); repeating a ref is a no-op.
func (s *Store) AwardPoints(ctx context.Context, memberID int64, day string, amount int, reason, ref string) (bool, error) {
	r, err := s.db.ExecContext(ctx, `INSERT INTO points(member_id,day,amount,reason,ref) VALUES(?,?,?,?,?)
		ON CONFLICT(member_id,ref) DO NOTHING`, memberID, day, amount, reason, ref)
	if err != nil {
		return false, err
	}
	n, err := r.RowsAffected()
	return n > 0, err
}

// LeaderRow is one line of the weekly leaderboard.
type LeaderRow struct {
	MemberID int64  `json:"member_id"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	Avatar   string `json:"avatar"`
	Points   int    `json:"points"`
}

// Leaderboard totals points for a family from weekStart for seven days.
func (s *Store) Leaderboard(ctx context.Context, familyID int64, weekStart time.Time) ([]LeaderRow, error) {
	from := weekStart.Format("2006-01-02")
	to := weekStart.AddDate(0, 0, 7).Format("2006-01-02")
	rows, err := s.db.QueryContext(ctx, `SELECT m.id,m.name,m.role,m.avatar,COALESCE(SUM(p.amount),0) AS pts
		FROM members m LEFT JOIN points p ON p.member_id=m.id AND p.day>=? AND p.day<?
		WHERE m.family_id=? GROUP BY m.id ORDER BY pts DESC, m.name`, from, to, familyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []LeaderRow{}
	for rows.Next() {
		var r LeaderRow
		if err := rows.Scan(&r.MemberID, &r.Name, &r.Role, &r.Avatar, &r.Points); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// PointsBalance is all points earned minus points spent on approved rewards.
func (s *Store) PointsBalance(ctx context.Context, memberID int64) (int, error) {
	var earned, spent int
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(amount),0) FROM points WHERE member_id=?`, memberID).Scan(&earned); err != nil {
		return 0, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(r.cost),0) FROM redemptions x JOIN rewards r ON r.id=x.reward_id
		WHERE x.member_id=? AND x.status IN ('requested','approved')`, memberID).Scan(&spent); err != nil {
		return 0, err
	}
	return earned - spent, nil
}

// CreateDare stores a new proposed dare.
func (s *Store) CreateDare(ctx context.Context, d game.Dare) (int64, error) {
	r, err := s.db.ExecContext(ctx, `INSERT INTO dares(family_id,from_member,to_member,title,category,daily_minutes,days,points,status,starts_on)
		VALUES(?,?,?,?,?,?,?,?,?,?)`, d.FamilyID, d.FromMember, d.ToMember, d.Title, d.Category, d.DailyMinute, d.Days, d.Points, game.DareProposed, d.StartsOn)
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}

// GetDare returns one dare.
func (s *Store) GetDare(ctx context.Context, id int64) (game.Dare, error) {
	var d game.Dare
	err := s.db.QueryRowContext(ctx, `SELECT id,family_id,from_member,to_member,title,category,daily_minutes,days,points,status,starts_on FROM dares WHERE id=?`, id).
		Scan(&d.ID, &d.FamilyID, &d.FromMember, &d.ToMember, &d.Title, &d.Category, &d.DailyMinute, &d.Days, &d.Points, &d.Status, &d.StartsOn)
	if errors.Is(err, sql.ErrNoRows) {
		return d, ErrNotFound
	}
	return d, err
}

// ListDares returns a family's dares, newest first.
func (s *Store) ListDares(ctx context.Context, familyID int64) ([]game.Dare, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,family_id,from_member,to_member,title,category,daily_minutes,days,points,status,starts_on FROM dares WHERE family_id=? ORDER BY id DESC`, familyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []game.Dare{}
	for rows.Next() {
		var d game.Dare
		if err := rows.Scan(&d.ID, &d.FamilyID, &d.FromMember, &d.ToMember, &d.Title, &d.Category, &d.DailyMinute, &d.Days, &d.Points, &d.Status, &d.StartsOn); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// SetDareStatus moves a dare to a new status.
func (s *Store) SetDareStatus(ctx context.Context, id int64, status string) error {
	_, err := s.db.ExecContext(ctx, `UPDATE dares SET status=? WHERE id=?`, status, id)
	return err
}

// Reward is something a parent offers for points.
type Reward struct {
	ID        int64  `json:"id"`
	FamilyID  int64  `json:"family_id"`
	Title     string `json:"title"`
	Cost      int    `json:"cost"`
	CreatedBy int64  `json:"created_by"`
}

// CreateReward adds a reward.
func (s *Store) CreateReward(ctx context.Context, r Reward) (int64, error) {
	res, err := s.db.ExecContext(ctx, `INSERT INTO rewards(family_id,title,cost,created_by) VALUES(?,?,?,?)`, r.FamilyID, r.Title, r.Cost, r.CreatedBy)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetReward returns one reward.
func (s *Store) GetReward(ctx context.Context, id int64) (Reward, error) {
	var r Reward
	err := s.db.QueryRowContext(ctx, `SELECT id,family_id,title,cost,created_by FROM rewards WHERE id=?`, id).Scan(&r.ID, &r.FamilyID, &r.Title, &r.Cost, &r.CreatedBy)
	if errors.Is(err, sql.ErrNoRows) {
		return r, ErrNotFound
	}
	return r, err
}

// ListRewards returns a family's rewards.
func (s *Store) ListRewards(ctx context.Context, familyID int64) ([]Reward, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id,family_id,title,cost,created_by FROM rewards WHERE family_id=? ORDER BY cost`, familyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Reward{}
	for rows.Next() {
		var r Reward
		if err := rows.Scan(&r.ID, &r.FamilyID, &r.Title, &r.Cost, &r.CreatedBy); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// Redemption is a kid's request to trade points for a reward.
type Redemption struct {
	ID        int64  `json:"id"`
	RewardID  int64  `json:"reward_id"`
	Title     string `json:"title"`
	Cost      int    `json:"cost"`
	MemberID  int64  `json:"member_id"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

// CreateRedemption records a request.
func (s *Store) CreateRedemption(ctx context.Context, rewardID, memberID int64, now time.Time) (int64, error) {
	r, err := s.db.ExecContext(ctx, `INSERT INTO redemptions(reward_id,member_id,status,created_at) VALUES(?,?,?,?)`,
		rewardID, memberID, game.RedeemRequested, now.UTC().Format(time.RFC3339))
	if err != nil {
		return 0, err
	}
	return r.LastInsertId()
}

// GetRedemption returns one redemption.
func (s *Store) GetRedemption(ctx context.Context, id int64) (Redemption, int64, error) {
	var x Redemption
	var familyID int64
	err := s.db.QueryRowContext(ctx, `SELECT x.id,x.reward_id,r.title,r.cost,x.member_id,x.status,x.created_at,r.family_id
		FROM redemptions x JOIN rewards r ON r.id=x.reward_id WHERE x.id=?`, id).
		Scan(&x.ID, &x.RewardID, &x.Title, &x.Cost, &x.MemberID, &x.Status, &x.CreatedAt, &familyID)
	if errors.Is(err, sql.ErrNoRows) {
		return x, 0, ErrNotFound
	}
	return x, familyID, err
}

// ListRedemptions returns a family's redemptions, newest first.
func (s *Store) ListRedemptions(ctx context.Context, familyID int64) ([]Redemption, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT x.id,x.reward_id,r.title,r.cost,x.member_id,x.status,x.created_at
		FROM redemptions x JOIN rewards r ON r.id=x.reward_id WHERE r.family_id=? ORDER BY x.id DESC`, familyID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Redemption{}
	for rows.Next() {
		var x Redemption
		if err := rows.Scan(&x.ID, &x.RewardID, &x.Title, &x.Cost, &x.MemberID, &x.Status, &x.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// DecideRedemption sets a redemption to approved or denied.
func (s *Store) DecideRedemption(ctx context.Context, id int64, status string, parentID int64) error {
	_, err := s.db.ExecContext(ctx, `UPDATE redemptions SET status=?, decided_by=? WHERE id=? AND status='requested'`, status, parentID, id)
	return err
}

// DeleteFamily removes a family and everything in it (account deletion).
func (s *Store) DeleteFamily(ctx context.Context, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	stmts := []string{
		`DELETE FROM redemptions WHERE reward_id IN (SELECT id FROM rewards WHERE family_id=?)`,
		`DELETE FROM rewards WHERE family_id=?`,
		`DELETE FROM dares WHERE family_id=?`,
		`DELETE FROM limits WHERE family_id=?`,
		`DELETE FROM points WHERE member_id IN (SELECT id FROM members WHERE family_id=?)`,
		`DELETE FROM usage WHERE member_id IN (SELECT id FROM members WHERE family_id=?)`,
		`DELETE FROM members WHERE family_id=?`,
		`DELETE FROM families WHERE id=?`,
	}
	for _, q := range stmts {
		if _, err := tx.ExecContext(ctx, q, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}
