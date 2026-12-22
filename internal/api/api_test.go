package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/raqolbi/go-scoreboard/internal/score"
	"github.com/raqolbi/go-scoreboard/internal/store"
)

func newTestServer(t *testing.T) http.Handler {
	t.Helper()
	return New(store.NewMemory()).Handler()
}

// do sends one request to the handler and returns the recorded response.
func do(h http.Handler, method, target, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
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
			h := newTestServer(t)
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
			if e.Error == "" || e.Field != tt.field {
				t.Errorf("error body = %+v, want field %q", e, tt.field)
			}
		})
	}
}

func TestTopScores(t *testing.T) {
	h := newTestServer(t)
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

// failingStore fails like a broken database, to test error answers.
type failingStore struct{ store.Store }

func (failingStore) Top(score.Board, int) ([]score.Score, error) {
	return nil, errors.New(`ERROR: relation "scores" does not exist (SQLSTATE 42P01)`)
}

func TestFailingStore(t *testing.T) {
	h := New(failingStore{}).Handler()

	rec := do(h, "GET", "/scores", "")
	body, _ := io.ReadAll(rec.Body)
	if rec.Code != http.StatusInternalServerError || strings.Contains(string(body), "relation") {
		t.Errorf("server error must not leak details: %d %s", rec.Code, body)
	}
	if rec := do(h, "GET", "/healthz", ""); rec.Code != http.StatusOK {
		t.Errorf("/healthz = %d, want 200 even when the store is broken", rec.Code)
	}
}
