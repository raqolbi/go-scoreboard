// Package config reads the server's settings from environment variables, the
// usual way to configure a program that runs on a server or in a container.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
)

// Config holds every setting of the server.
type Config struct {
	Addr             string
	DatabaseURL      string
	AllowedOrigins   []string
	TrustProxy       bool
	SubmitsPerMinute int
	LogLevel         slog.Level
}

// Load reads the settings with getenv, which is os.Getenv in the program and a
// small map in tests. It reports every problem at once, not just the first.
func Load(getenv func(string) string) (Config, error) {
	c := Config{
		Addr:             getenv("SCOREBOARD_ADDR"),
		DatabaseURL:      getenv("DATABASE_URL"),
		SubmitsPerMinute: 10,
		LogLevel:         slog.LevelInfo,
	}
	var problems []error

	if c.Addr == "" {
		c.Addr = ":8080"
	}
	if c.DatabaseURL == "" {
		problems = append(problems, errors.New("DATABASE_URL is required"))
	}
	for _, origin := range strings.Split(getenv("SCOREBOARD_ALLOWED_ORIGINS"), ",") {
		if origin = strings.TrimSpace(origin); origin != "" {
			c.AllowedOrigins = append(c.AllowedOrigins, strings.TrimSuffix(origin, "/"))
		}
	}
	if v := getenv("SCOREBOARD_TRUST_PROXY"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			problems = append(problems, fmt.Errorf("SCOREBOARD_TRUST_PROXY must be true or false, not %q", v))
		}
		c.TrustProxy = b
	}
	if v := getenv("SCOREBOARD_SUBMITS_PER_MINUTE"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			problems = append(problems, fmt.Errorf("SCOREBOARD_SUBMITS_PER_MINUTE must be a whole number of at least 1, not %q", v))
		}
		c.SubmitsPerMinute = n
	}
	if v := getenv("SCOREBOARD_LOG_LEVEL"); v != "" {
		if err := c.LogLevel.UnmarshalText([]byte(v)); err != nil {
			problems = append(problems, fmt.Errorf("SCOREBOARD_LOG_LEVEL must be debug, info, warn or error, not %q", v))
		}
	}
	return c, errors.Join(problems...)
}
