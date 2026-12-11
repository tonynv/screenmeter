package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/tonynv/screenmeter/api/mock"
	"github.com/tonynv/screenmeter/api/store"
)

// Thursday Dec 10 2026, so the mock week runs Monday Dec 7 to today.
var today = time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)

type env struct {
	t   *testing.T
	ts  *httptest.Server
	fid int64
	ids map[string]int64
}

func setup(t *testing.T) *env {
	t.Helper()
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	res, err := mock.Seed(context.Background(), st, today)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer((&Server{Store: st, Now: func() time.Time { return today }}).Routes())
	t.Cleanup(ts.Close)
	return &env{t: t, ts: ts, fid: res.FamilyID, ids: res.Members}
}

func (e *env) do(method, who, path string, body any, out any) int {
	e.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req, _ := http.NewRequest(method, fmt.Sprintf("%s/api/families/%d%s", e.ts.URL, e.fid, path), &buf)
	if who != "" {
		req.Header.Set("X-Member-ID", fmt.Sprint(e.ids[who]))
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	if out != nil {
		_ = json.NewDecoder(resp.Body).Decode(out)
	}
	return resp.StatusCode
}

func TestAuthAndFamily(t *testing.T) {
	e := setup(t)
	if code := e.do("GET", "", "", nil, nil); code != 401 {
		t.Fatalf("no header: got %d", code)
	}
	var f store.Family
	if code := e.do("GET", "[MOCK] Maya", "", nil, &f); code != 200 || len(f.Members) != 4 {
		t.Fatalf("family: %d %+v", code, f)
	}
}

func TestLeaderboardFromMockWeek(t *testing.T) {
	e := setup(t)
	var lb struct {
		WeekStart string            `json:"week_start"`
		Rows      []store.LeaderRow `json:"rows"`
	}
	if code := e.do("GET", "[MOCK] Leo", "/leaderboard", nil, &lb); code != 200 {
		t.Fatalf("code %d", code)
	}
	if lb.WeekStart != "2026-12-07" || len(lb.Rows) != 4 {
		t.Fatalf("got %+v", lb)
	}
	// Mon-Wed are scored. Mom (30 limit: 15,30,45) kept 2 days; Leo (45: 30,45,60) kept 2;
	// Maya (60: 45,75,60) kept 2; Dad (45: 60,30,45) kept 2.
	for _, r := range lb.Rows {
		if r.Points != 20 {
			t.Errorf("%s: %d points, want 20", r.Name, r.Points)
		}
	}
}

func TestLimitsRules(t *testing.T) {
	e := setup(t)
	// A kid can put a limit on a parent.
	if code := e.do("POST", "[MOCK] Leo", "/limits", map[string]any{"applies_to": e.ids["[MOCK] Dad"], "category": "Games", "daily_minutes": 30}, nil); code != 201 {
		t.Fatalf("kid->parent limit: %d", code)
	}
	// A kid can't change their own limit.
	if code := e.do("POST", "[MOCK] Maya", "/limits", map[string]any{"applies_to": e.ids["[MOCK] Maya"], "category": "Social", "daily_minutes": 600}, nil); code != 403 {
		t.Fatalf("kid self limit: %d", code)
	}
	// Bad minutes are rejected.
	if code := e.do("POST", "[MOCK] Mom", "/limits", map[string]any{"applies_to": e.ids["[MOCK] Maya"], "category": "Social", "daily_minutes": 50}, nil); code != 400 {
		t.Fatalf("bad minutes: %d", code)
	}
}

func TestScoreDayIsIdempotent(t *testing.T) {
	e := setup(t)
	var out map[string]int
	e.do("POST", "[MOCK] Mom", "/days/2026-12-10/score", nil, &out)
	first := out["limit_awards"]
	e.do("POST", "[MOCK] Mom", "/days/2026-12-10/score", nil, &out)
	if out["limit_awards"] != 0 || first == 0 {
		t.Fatalf("first %d, second %d", first, out["limit_awards"])
	}
}

func TestDareFlow(t *testing.T) {
	e := setup(t)
	var ds []map[string]any
	e.do("GET", "[MOCK] Dad", "/dares", nil, &ds)
	id := int64(ds[0]["id"].(float64))
	if code := e.do("POST", "[MOCK] Maya", fmt.Sprintf("/dares/%d/accept", id), nil, nil); code != 403 {
		t.Fatalf("sender accepted own dare: %d", code)
	}
	if code := e.do("POST", "[MOCK] Dad", fmt.Sprintf("/dares/%d/accept", id), nil, nil); code != 200 {
		t.Fatalf("accept: %d", code)
	}
	// Dad keeps Social at or under 30 minutes for the 3 dare days.
	for _, d := range []string{"2026-12-11", "2026-12-12", "2026-12-13"} {
		if code := e.do("POST", "[MOCK] Dad", "/usage", map[string]any{"day": d, "category": "Social", "minutes": 30}, nil); code != 204 {
			t.Fatalf("usage: %d", code)
		}
	}
	var out map[string]int
	e.do("POST", "[MOCK] Mom", "/days/2026-12-13/score", nil, &out)
	if out["dares_settled"] != 1 {
		t.Fatalf("settled %v", out)
	}
	var bal map[string]int
	e.do("GET", "[MOCK] Dad", fmt.Sprintf("/balance/%d", e.ids["[MOCK] Dad"]), nil, &bal)
	// 20 from the mock week + 25 dare + limit awards on Dec 13 (30 <= 45) = 55.
	if bal["balance"] != 55 {
		t.Fatalf("dad balance %d", bal["balance"])
	}
}

func TestRewardNeedsParent(t *testing.T) {
	e := setup(t)
	var rws []store.Reward
	e.do("GET", "[MOCK] Maya", "/rewards", nil, &rws)
	var cheapest store.Reward
	for _, r := range rws {
		if r.Cost == 30 {
			cheapest = r
		}
	}
	// Maya has 20 points; the 30-point reward is refused.
	if code := e.do("POST", "[MOCK] Maya", fmt.Sprintf("/rewards/%d/redeem", cheapest.ID), nil, nil); code != 409 {
		t.Fatalf("redeem without points: %d", code)
	}
	// Earn today's 10 points, then ask.
	e.do("POST", "[MOCK] Mom", "/days/2026-12-10/score", nil, nil)
	var x map[string]any
	if code := e.do("POST", "[MOCK] Maya", fmt.Sprintf("/rewards/%d/redeem", cheapest.ID), nil, &x); code != 201 {
		t.Fatalf("redeem: %d", code)
	}
	rid := int64(x["id"].(float64))
	if code := e.do("POST", "[MOCK] Maya", fmt.Sprintf("/redemptions/%d/approve", rid), nil, nil); code != 403 {
		t.Fatalf("kid approved own reward: %d", code)
	}
	if code := e.do("POST", "[MOCK] Mom", fmt.Sprintf("/redemptions/%d/approve", rid), nil, nil); code != 200 {
		t.Fatalf("parent approve: %d", code)
	}
	if code := e.do("POST", "[MOCK] Kid", "/rewards", map[string]any{"title": "x", "cost": 5}, nil); code != 403 {
		t.Fatalf("unknown member created reward: %d", code)
	}
	if code := e.do("POST", "[MOCK] Leo", "/rewards", map[string]any{"title": "x", "cost": 5}, nil); code != 403 {
		t.Fatalf("kid created reward: %d", code)
	}
}

func TestDeleteFamilyParentOnly(t *testing.T) {
	e := setup(t)
	if code := e.do("DELETE", "[MOCK] Leo", "", nil, nil); code != 403 {
		t.Fatalf("kid deleted family: %d", code)
	}
	if code := e.do("DELETE", "[MOCK] Dad", "", nil, nil); code != 204 {
		t.Fatalf("delete: %d", code)
	}
	if code := e.do("GET", "[MOCK] Dad", "", nil, nil); code != 403 {
		t.Fatalf("after delete: %d", code)
	}
}
