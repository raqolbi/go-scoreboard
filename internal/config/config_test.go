package config

import (
	"log/slog"
	"slices"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string {
	return func(key string) string { return m[key] }
}

func TestLoadDefaults(t *testing.T) {
	c, err := Load(env(map[string]string{"DATABASE_URL": "postgres://x"}))
	if err != nil {
		t.Fatal(err)
	}
	if c.Addr != ":8080" || c.SubmitsPerMinute != 10 || c.TrustProxy || c.LogLevel != slog.LevelInfo || c.AllowedOrigins != nil {
		t.Errorf("defaults = %+v", c)
	}
}

func TestLoadAll(t *testing.T) {
	c, err := Load(env(map[string]string{
		"DATABASE_URL":                  "postgres://x",
		"SCOREBOARD_ADDR":               "127.0.0.1:9000",
		"SCOREBOARD_ALLOWED_ORIGINS":    "https://raqolbi.my.id/, http://localhost:5173",
		"SCOREBOARD_TRUST_PROXY":        "true",
		"SCOREBOARD_SUBMITS_PER_MINUTE": "3",
		"SCOREBOARD_LOG_LEVEL":          "debug",
	}))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"https://raqolbi.my.id", "http://localhost:5173"}
	if c.Addr != "127.0.0.1:9000" || !slices.Equal(c.AllowedOrigins, want) || !c.TrustProxy || c.SubmitsPerMinute != 3 || c.LogLevel != slog.LevelDebug {
		t.Errorf("config = %+v", c)
	}
}

func TestLoadReportsEveryProblem(t *testing.T) {
	_, err := Load(env(map[string]string{
		"SCOREBOARD_TRUST_PROXY":        "maybe",
		"SCOREBOARD_SUBMITS_PER_MINUTE": "0",
		"SCOREBOARD_LOG_LEVEL":          "loud",
	}))
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, name := range []string{"DATABASE_URL", "SCOREBOARD_TRUST_PROXY", "SCOREBOARD_SUBMITS_PER_MINUTE", "SCOREBOARD_LOG_LEVEL"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error does not mention %s: %v", name, err)
		}
	}
}
