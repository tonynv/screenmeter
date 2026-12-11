// Package httpapi serves the Screen Meter JSON API.
//
// Who is calling comes from the X-Member-ID header. That is a [TEST]-only
// stand-in for Sign in with Apple, which replaces it before any release.
package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/tonynv/screenmeter/api/internal/game"
	"github.com/tonynv/screenmeter/api/store"
)

// Server holds the API's dependencies.
type Server struct {
	Store *store.Store
	Now   func() time.Time
}

// Routes returns the HTTP handler.
func (s *Server) Routes() http.Handler {
	if s.Now == nil {
		s.Now = time.Now
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, 200, map[string]string{"status": "ok"}) })

	mux.HandleFunc("GET /api/families/{fid}", s.member(s.getFamily))
	mux.HandleFunc("DELETE /api/families/{fid}", s.member(s.parentOnly(s.deleteFamily)))
	mux.HandleFunc("GET /api/families/{fid}/leaderboard", s.member(s.leaderboard))
	mux.HandleFunc("GET /api/families/{fid}/limits", s.member(s.listLimits))
	mux.HandleFunc("POST /api/families/{fid}/limits", s.member(s.setLimit))
	mux.HandleFunc("GET /api/families/{fid}/usage/{day}", s.member(s.usageForDay))
	mux.HandleFunc("POST /api/families/{fid}/usage", s.member(s.recordUsage))
	mux.HandleFunc("POST /api/families/{fid}/days/{day}/score", s.member(s.scoreDay))
	mux.HandleFunc("GET /api/families/{fid}/dares", s.member(s.listDares))
	mux.HandleFunc("POST /api/families/{fid}/dares", s.member(s.createDare))
	mux.HandleFunc("POST /api/families/{fid}/dares/{id}/{action}", s.member(s.answerDare))
	mux.HandleFunc("GET /api/families/{fid}/rewards", s.member(s.listRewards))
	mux.HandleFunc("POST /api/families/{fid}/rewards", s.member(s.parentOnly(s.createReward)))
	mux.HandleFunc("POST /api/families/{fid}/rewards/{id}/redeem", s.member(s.redeem))
	mux.HandleFunc("GET /api/families/{fid}/redemptions", s.member(s.listRedemptions))
	mux.HandleFunc("POST /api/families/{fid}/redemptions/{id}/{action}", s.member(s.parentOnly(s.decideRedemption)))
	mux.HandleFunc("GET /api/families/{fid}/balance/{mid}", s.member(s.balance))
	return logRequests(cors(mux))
}

type handler func(w http.ResponseWriter, r *http.Request, me store.Member) error

type httpError struct {
	code int
	msg  string
}

func (e httpError) Error() string { return e.msg }

func bad(msg string) error       { return httpError{400, msg} }
func forbidden(msg string) error { return httpError{403, msg} }

// member resolves the caller and checks they belong to the family in the path.
func (s *Server) member(h handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fid, err := strconv.ParseInt(r.PathValue("fid"), 10, 64)
		if err != nil {
			writeErr(w, bad("bad family id"))
			return
		}
		mid, err := strconv.ParseInt(r.Header.Get("X-Member-ID"), 10, 64)
		if err != nil {
			writeErr(w, httpError{401, "X-Member-ID header required"})
			return
		}
		me, err := s.Store.GetMember(r.Context(), mid)
		if err != nil || me.FamilyID != fid {
			writeErr(w, forbidden("not a member of this family"))
			return
		}
		if err := h(w, r, me); err != nil {
			writeErr(w, err)
		}
	}
}

// parentOnly lets only a parent through (the server side of the parental gate).
func (s *Server) parentOnly(h handler) handler {
	return func(w http.ResponseWriter, r *http.Request, me store.Member) error {
		if me.Role != "parent" {
			return forbidden("a parent has to do this")
		}
		return h(w, r, me)
	}
}

func (s *Server) getFamily(w http.ResponseWriter, r *http.Request, me store.Member) error {
	f, err := s.Store.GetFamily(r.Context(), me.FamilyID)
	if err != nil {
		return err
	}
	writeJSON(w, 200, f)
	return nil
}

func (s *Server) deleteFamily(w http.ResponseWriter, r *http.Request, me store.Member) error {
	if err := s.Store.DeleteFamily(r.Context(), me.FamilyID); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) leaderboard(w http.ResponseWriter, r *http.Request, me store.Member) error {
	at := s.Now()
	if q := r.URL.Query().Get("week"); q != "" {
		t, err := time.Parse("2006-01-02", q)
		if err != nil {
			return bad("week must be YYYY-MM-DD")
		}
		at = t
	}
	start := game.WeekStart(at)
	rows, err := s.Store.Leaderboard(r.Context(), me.FamilyID, start)
	if err != nil {
		return err
	}
	writeJSON(w, 200, map[string]any{"week_start": start.Format("2006-01-02"), "rows": rows})
	return nil
}

func (s *Server) listLimits(w http.ResponseWriter, r *http.Request, me store.Member) error {
	ls, err := s.Store.ListLimits(r.Context(), me.FamilyID)
	if err != nil {
		return err
	}
	writeJSON(w, 200, ls)
	return nil
}

// setLimit lets anyone set a limit on someone else in the family. Kids can
// set limits on parents too; that is the game. Only a parent can change a
// kid's own limit, so a kid can't loosen their own.
func (s *Server) setLimit(w http.ResponseWriter, r *http.Request, me store.Member) error {
	var l game.Limit
	if err := json.NewDecoder(r.Body).Decode(&l); err != nil {
		return bad("bad json")
	}
	l.FamilyID, l.SetBy = me.FamilyID, me.ID
	if err := l.Validate(); err != nil {
		return bad(err.Error())
	}
	target, err := s.Store.GetMember(r.Context(), l.AppliesTo)
	if err != nil || target.FamilyID != me.FamilyID {
		return bad("applies_to is not in this family")
	}
	if target.ID == me.ID && me.Role == "kid" {
		return forbidden("ask a parent to change your own limit")
	}
	id, err := s.Store.UpsertLimit(r.Context(), l)
	if err != nil {
		return err
	}
	l.ID = id
	writeJSON(w, 201, l)
	return nil
}

type usageIn struct {
	MemberID int64  `json:"member_id"`
	Day      string `json:"day"`
	Category string `json:"category"`
	Minutes  int    `json:"minutes"`
}

// recordUsage takes a threshold report from a member's own device.
func (s *Server) recordUsage(w http.ResponseWriter, r *http.Request, me store.Member) error {
	var in usageIn
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		return bad("bad json")
	}
	if in.MemberID == 0 {
		in.MemberID = me.ID
	}
	if in.MemberID != me.ID {
		return forbidden("a device reports only its own member's usage")
	}
	if _, err := time.Parse("2006-01-02", in.Day); err != nil || in.Category == "" {
		return bad("day (YYYY-MM-DD) and category are required")
	}
	if err := s.Store.RecordUsage(r.Context(), me.ID, in.Day, in.Category, in.Minutes); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) usageForDay(w http.ResponseWriter, r *http.Request, me store.Member) error {
	day := r.PathValue("day")
	if _, err := time.Parse("2006-01-02", day); err != nil {
		return bad("day must be YYYY-MM-DD")
	}
	rows, err := s.Store.UsageForDay(r.Context(), me.FamilyID, day)
	if err != nil {
		return err
	}
	writeJSON(w, 200, rows)
	return nil
}

// scoreDay awards points for a finished day. It is safe to run more than once.
func (s *Server) scoreDay(w http.ResponseWriter, r *http.Request, me store.Member) error {
	day := r.PathValue("day")
	d, err := time.Parse("2006-01-02", day)
	if err != nil {
		return bad("day must be YYYY-MM-DD")
	}
	ctx := r.Context()
	limits, err := s.Store.ListLimits(ctx, me.FamilyID)
	if err != nil {
		return err
	}
	awarded := 0
	for _, l := range limits {
		used, err := s.Store.UsageFor(ctx, l.AppliesTo, day, l.Category)
		if err != nil {
			return err
		}
		if game.KeptLimit(l, used) {
			ref := fmt.Sprintf("limit:%d:%s", l.ID, day)
			ok, err := s.Store.AwardPoints(ctx, l.AppliesTo, day, game.DailyLimitPoints, "Kept "+l.Category+" limit", ref)
			if err != nil {
				return err
			}
			if ok {
				awarded++
			}
		}
	}
	dares, err := s.Store.ListDares(ctx, me.FamilyID)
	if err != nil {
		return err
	}
	settled := 0
	for _, dr := range dares {
		if dr.Status != game.DareAccepted {
			continue
		}
		start, err := time.Parse("2006-01-02", dr.StartsOn)
		if err != nil {
			continue
		}
		last := start.AddDate(0, 0, dr.Days-1)
		if d.Before(last) {
			continue
		}
		won := true
		for i := 0; i < dr.Days; i++ {
			dd := start.AddDate(0, 0, i).Format("2006-01-02")
			used, err := s.Store.UsageFor(ctx, dr.ToMember, dd, dr.Category)
			if err != nil {
				return err
			}
			if used > dr.DailyMinute {
				won = false
				break
			}
		}
		status := game.DareLost
		if won {
			status = game.DareWon
			if _, err := s.Store.AwardPoints(ctx, dr.ToMember, last.Format("2006-01-02"), dr.Points, "Won dare: "+dr.Title, fmt.Sprintf("dare:%d", dr.ID)); err != nil {
				return err
			}
		}
		if err := s.Store.SetDareStatus(ctx, dr.ID, status); err != nil {
			return err
		}
		settled++
	}
	writeJSON(w, 200, map[string]int{"limit_awards": awarded, "dares_settled": settled})
	return nil
}

func (s *Server) listDares(w http.ResponseWriter, r *http.Request, me store.Member) error {
	ds, err := s.Store.ListDares(r.Context(), me.FamilyID)
	if err != nil {
		return err
	}
	writeJSON(w, 200, ds)
	return nil
}

func (s *Server) createDare(w http.ResponseWriter, r *http.Request, me store.Member) error {
	var d game.Dare
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		return bad("bad json")
	}
	d.FamilyID, d.FromMember = me.FamilyID, me.ID
	if d.StartsOn == "" {
		d.StartsOn = s.Now().AddDate(0, 0, 1).Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", d.StartsOn); err != nil {
		return bad("starts_on must be YYYY-MM-DD")
	}
	if err := d.Validate(); err != nil {
		return bad(err.Error())
	}
	to, err := s.Store.GetMember(r.Context(), d.ToMember)
	if err != nil || to.FamilyID != me.FamilyID {
		return bad("to_member is not in this family")
	}
	id, err := s.Store.CreateDare(r.Context(), d)
	if err != nil {
		return err
	}
	d.ID, d.Status = id, game.DareProposed
	writeJSON(w, 201, d)
	return nil
}

// answerDare lets the member who got the dare accept or decline it.
func (s *Server) answerDare(w http.ResponseWriter, r *http.Request, me store.Member) error {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return bad("bad dare id")
	}
	to := map[string]string{"accept": game.DareAccepted, "decline": game.DareDeclined}[r.PathValue("action")]
	if to == "" {
		return bad("action must be accept or decline")
	}
	d, err := s.Store.GetDare(r.Context(), id)
	if err != nil || d.FamilyID != me.FamilyID {
		return httpError{404, "dare not found"}
	}
	if d.ToMember != me.ID {
		return forbidden("only the person dared can answer")
	}
	if !game.CanMove(d.Status, to) {
		return httpError{409, "dare is already " + d.Status}
	}
	if err := s.Store.SetDareStatus(r.Context(), id, to); err != nil {
		return err
	}
	d.Status = to
	writeJSON(w, 200, d)
	return nil
}

func (s *Server) listRewards(w http.ResponseWriter, r *http.Request, me store.Member) error {
	rs, err := s.Store.ListRewards(r.Context(), me.FamilyID)
	if err != nil {
		return err
	}
	writeJSON(w, 200, rs)
	return nil
}

func (s *Server) createReward(w http.ResponseWriter, r *http.Request, me store.Member) error {
	var rw store.Reward
	if err := json.NewDecoder(r.Body).Decode(&rw); err != nil {
		return bad("bad json")
	}
	if rw.Title == "" || rw.Cost < 1 || rw.Cost > 10000 {
		return bad("title and a cost of 1 to 10000 points are required")
	}
	rw.FamilyID, rw.CreatedBy = me.FamilyID, me.ID
	id, err := s.Store.CreateReward(r.Context(), rw)
	if err != nil {
		return err
	}
	rw.ID = id
	writeJSON(w, 201, rw)
	return nil
}

func (s *Server) redeem(w http.ResponseWriter, r *http.Request, me store.Member) error {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return bad("bad reward id")
	}
	rw, err := s.Store.GetReward(r.Context(), id)
	if err != nil || rw.FamilyID != me.FamilyID {
		return httpError{404, "reward not found"}
	}
	bal, err := s.Store.PointsBalance(r.Context(), me.ID)
	if err != nil {
		return err
	}
	if bal < rw.Cost {
		return httpError{409, fmt.Sprintf("needs %d points, you have %d", rw.Cost, bal)}
	}
	rid, err := s.Store.CreateRedemption(r.Context(), rw.ID, me.ID, s.Now())
	if err != nil {
		return err
	}
	writeJSON(w, 201, map[string]any{"id": rid, "status": game.RedeemRequested})
	return nil
}

func (s *Server) listRedemptions(w http.ResponseWriter, r *http.Request, me store.Member) error {
	xs, err := s.Store.ListRedemptions(r.Context(), me.FamilyID)
	if err != nil {
		return err
	}
	writeJSON(w, 200, xs)
	return nil
}

// decideRedemption is the parent's yes or no. Money, such as an Apple Cash
// allowance, is sent by the parent in Apple's own Wallet app, not here.
func (s *Server) decideRedemption(w http.ResponseWriter, r *http.Request, me store.Member) error {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return bad("bad redemption id")
	}
	to := map[string]string{"approve": game.RedeemApproved, "deny": game.RedeemDenied}[r.PathValue("action")]
	if to == "" {
		return bad("action must be approve or deny")
	}
	x, fid, err := s.Store.GetRedemption(r.Context(), id)
	if err != nil || fid != me.FamilyID {
		return httpError{404, "redemption not found"}
	}
	if x.Status != game.RedeemRequested {
		return httpError{409, "already " + x.Status}
	}
	if err := s.Store.DecideRedemption(r.Context(), id, to, me.ID); err != nil {
		return err
	}
	x.Status = to
	writeJSON(w, 200, x)
	return nil
}

func (s *Server) balance(w http.ResponseWriter, r *http.Request, me store.Member) error {
	mid, err := strconv.ParseInt(r.PathValue("mid"), 10, 64)
	if err != nil {
		return bad("bad member id")
	}
	m, err := s.Store.GetMember(r.Context(), mid)
	if err != nil || m.FamilyID != me.FamilyID {
		return httpError{404, "member not found"}
	}
	b, err := s.Store.PointsBalance(r.Context(), mid)
	if err != nil {
		return err
	}
	writeJSON(w, 200, map[string]int{"balance": b})
	return nil
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, err error) {
	var he httpError
	switch {
	case errors.As(err, &he):
		writeJSON(w, he.code, map[string]string{"error": he.msg})
	case errors.Is(err, store.ErrNotFound):
		writeJSON(w, 404, map[string]string{"error": "not found"})
	default:
		log.Printf("error: %v", err)
		writeJSON(w, 500, map[string]string{"error": "server error"})
	}
}

// cors lets the Expo web preview call the API during local development.
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Member-ID")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}
