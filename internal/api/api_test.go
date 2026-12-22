package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/raqolbi/go-scoreboard/internal/score"
	"github.com/raqolbi/go-scoreboard/internal/store"
)

func newTestServer(t *testing.T, opts Options) (*Server, http.Handler) {
	t.Helper()
	log := slog.New(slog.DiscardHandler)
	s := New(store.NewMemory(), log, opts)
	return s, s.Handler()
}

// do sends one request to the handler and returns the recorded response.
func do(h http.Handler, method, target, body string, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestAddScore(t *testing.T) {
	tests := []struct {
		name   string
		body   string
		status int
		field  string
	}{
		{"good score", `{"player":"Rama","board":"easy","moves":12,"seconds":40}`, http.StatusCreated, ""},
		{"not JSON", `player=Rama`, http.StatusBadRequest, ""},
		{"unknown field", `{"player":"Rama","board":"easy","moves":12,"seconds":40,"id":99}`, http.StatusBadRequest, ""},
		{"two objects", `{"player":"A","board":"easy","moves":12,"seconds":4}{}`, http.StatusBadRequest, ""},
		{"wrong type", `{"player":"Rama","board":"easy","moves":"twelve","seconds":40}`, http.StatusBadRequest, ""},
		{"missing player", `{"board":"easy","moves":12,"seconds":40}`, http.StatusUnprocessableEntity, "player"},
		{"impossible moves", `{"player":"Rama","board":"hard","moves":12,"seconds":40}`, http.StatusUnprocessableEntity, "moves"},
		{"too large", `{"player":"` + strings.Repeat("a", 2000) + `"}`, http.StatusRequestEntityTooLarge, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, h := newTestServer(t, Options{})
			rec := do(h, "POST", "/scores", tt.body)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d; body %s", rec.Code, tt.status, rec.Body)
			}
			if tt.status == http.StatusCreated {
				var got score.Score
				if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
					t.Fatal(err)
				}
				if got.ID != 1 || got.Player != "Rama" || got.CreatedAt.IsZero() {
					t.Errorf("saved score = %+v", got)
				}
				return
			}
			var e errorResponse
			if err := json.NewDecoder(rec.Body).Decode(&e); err != nil {
				t.Fatal(err)
			}
			if e.Error == "" || e.Field != tt.field || e.RequestID == "" {
				t.Errorf("error body = %+v, want field %q and a request ID", e, tt.field)
			}
		})
	}
}

func TestTopScores(t *testing.T) {
	_, h := newTestServer(t, Options{})
	for _, body := range []string{
		`{"player":"slow","board":"easy","moves":10,"seconds":90}`,
		`{"player":"best","board":"easy","moves":9,"seconds":60}`,
		`{"player":"hard","board":"hard","moves":20,"seconds":60}`,
	} {
		if rec := do(h, "POST", "/scores", body); rec.Code != http.StatusCreated {
			t.Fatalf("setup: %d %s", rec.Code, rec.Body)
		}
	}

	rec := do(h, "GET", "/scores?board=easy", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var got topResponse
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Board != score.Easy || len(got.Scores) != 2 || got.Scores[0].Player != "best" {
		t.Errorf("GET /scores = %+v", got)
	}

	for _, target := range []string{"/scores?board=medium", "/scores?limit=0", "/scores?limit=abc", "/scores?limit=101"} {
		if rec := do(h, "GET", target, ""); rec.Code != http.StatusBadRequest {
			t.Errorf("GET %s = %d, want 400", target, rec.Code)
		}
	}
	if rec := do(h, "DELETE", "/scores", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE /scores = %d, want 405", rec.Code)
	}
}

func TestRateLimit(t *testing.T) {
	_, h := newTestServer(t, Options{SubmitsPerMinute: 2})
	body := `{"player":"Rama","board":"easy","moves":12,"seconds":40}`
	for i := range 2 {
		if rec := do(h, "POST", "/scores", body); rec.Code != http.StatusCreated {
			t.Fatalf("score %d: status %d", i+1, rec.Code)
		}
	}
	rec := do(h, "POST", "/scores", body)
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") == "" {
		t.Errorf("third score: status %d, Retry-After %q", rec.Code, rec.Header().Get("Retry-After"))
	}
	// Reading the board is not limited.
	if rec := do(h, "GET", "/scores", ""); rec.Code != http.StatusOK {
		t.Errorf("GET after limit = %d", rec.Code)
	}
}

func TestLimiterWindow(t *testing.T) {
	now := time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)
	l := newLimiter(1, time.Minute, func() time.Time { return now })
	if ok, _ := l.allow("a"); !ok {
		t.Fatal("first request refused")
	}
	if ok, wait := l.allow("a"); ok || wait != "61" {
		t.Errorf("second request: ok=%v wait=%q", ok, wait)
	}
	if ok, _ := l.allow("b"); !ok {
		t.Error("another address must have its own count")
	}
	now = now.Add(time.Minute)
	if ok, _ := l.allow("a"); !ok {
		t.Error("a new window must start after a minute")
	}
}

func TestClientIP(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "127.0.0.1:5555"
	req.Header.Set("X-Forwarded-For", "6.6.6.6, 203.0.113.7")

	if ip := (&Server{}).clientIP(req); ip != "127.0.0.1" {
		t.Errorf("without TrustProxy got %q, want the connection's address", ip)
	}
	if ip := (&Server{opts: Options{TrustProxy: true}}).clientIP(req); ip != "203.0.113.7" {
		t.Errorf("with TrustProxy got %q, want the address the proxy added", ip)
	}
}

func TestCORS(t *testing.T) {
	_, h := newTestServer(t, Options{AllowedOrigins: []string{"https://raqolbi.my.id"}})

	pre := do(h, "OPTIONS", "/scores", "", "Origin", "https://raqolbi.my.id", "Access-Control-Request-Method", "POST")
	if pre.Code != http.StatusNoContent || pre.Header().Get("Access-Control-Allow-Origin") != "https://raqolbi.my.id" {
		t.Errorf("allowed preflight: %d %v", pre.Code, pre.Header())
	}
	bad := do(h, "OPTIONS", "/scores", "", "Origin", "https://evil.example", "Access-Control-Request-Method", "POST")
	if bad.Code != http.StatusForbidden || bad.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Errorf("other website's preflight: %d %v", bad.Code, bad.Header())
	}
	get := do(h, "GET", "/scores", "", "Origin", "https://raqolbi.my.id")
	if get.Header().Get("Access-Control-Allow-Origin") != "https://raqolbi.my.id" {
		t.Errorf("GET from the allowed website lacks the CORS header")
	}
}

func TestRequestID(t *testing.T) {
	_, h := newTestServer(t, Options{})
	if id := do(h, "GET", "/healthz", "").Header().Get("X-Request-Id"); len(id) != 16 {
		t.Errorf("new ID = %q", id)
	}
	if id := do(h, "GET", "/healthz", "", "X-Request-Id", "from-the-proxy-123").Header().Get("X-Request-Id"); id != "from-the-proxy-123" {
		t.Errorf("kept ID = %q", id)
	}
	if id := do(h, "GET", "/healthz", "", "X-Request-Id", "bad id\n").Header().Get("X-Request-Id"); id == "bad id\n" {
		t.Error("an unsafe ID must be replaced")
	}
}

// panicStore crashes on every call, to test withRecover.
type panicStore struct{ store.Store }

func (panicStore) Top(context.Context, score.Board, int) ([]score.Score, error) { panic("boom") }

func TestRecover(t *testing.T) {
	s := New(panicStore{}, slog.New(slog.DiscardHandler), Options{})
	rec := do(s.Handler(), "GET", "/scores", "")
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
}

// failingStore fails like a broken database, to test /readyz and error answers.
type failingStore struct{ store.Store }

func (failingStore) Top(context.Context, score.Board, int) ([]score.Score, error) {
	return nil, errors.New(`ERROR: relation "scores" does not exist (SQLSTATE 42P01)`)
}
func (failingStore) Ping(context.Context) error { return errors.New("connection refused") }

func TestFailingStore(t *testing.T) {
	s := New(failingStore{}, slog.New(slog.DiscardHandler), Options{})
	h := s.Handler()

	rec := do(h, "GET", "/scores", "")
	body, _ := io.ReadAll(rec.Body)
	if rec.Code != http.StatusInternalServerError || strings.Contains(string(body), "relation") {
		t.Errorf("server error must not leak details: %d %s", rec.Code, body)
	}
	if rec := do(h, "GET", "/readyz", ""); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("/readyz = %d, want 503", rec.Code)
	}
	if rec := do(h, "GET", "/healthz", ""); rec.Code != http.StatusOK {
		t.Errorf("/healthz = %d, want 200 even when the database is down", rec.Code)
	}
}
