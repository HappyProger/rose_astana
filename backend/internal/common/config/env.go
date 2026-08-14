package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

// The helpers below deliberately fall back to the default on a malformed
// value rather than failing. Every field that must be correct is re-checked
// in Config.validate, which reports all problems at once instead of aborting
// on the first bad variable.

func stringEnv(key, fallback string) string {
	if v, ok := lookup(key); ok {
		return v
	}
	return fallback
}

func intEnv(key string, fallback int) int {
	v, ok := lookup(key)
	if !ok {
		return fallback
	}
	parsed, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return parsed
}

func boolEnv(key string, fallback bool) bool {
	v, ok := lookup(key)
	if !ok {
		return fallback
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return parsed
}

// durationEnv accepts Go duration syntax ("30s", "15m", "24h"). A bare
// integer is rejected on purpose: "30" is ambiguous between seconds and
// milliseconds, and silently guessing wrong is worse than using the default.
func durationEnv(key string, fallback time.Duration) time.Duration {
	v, ok := lookup(key)
	if !ok {
		return fallback
	}
	parsed, err := time.ParseDuration(v)
	if err != nil || parsed <= 0 {
		return fallback
	}
	return parsed
}

// sliceEnv splits a comma-separated list, trimming whitespace and dropping
// empty entries so "a, b," yields exactly two values.
func sliceEnv(key string, fallback []string) []string {
	v, ok := lookup(key)
	if !ok {
		return fallback
	}

	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}

// lookup treats a variable set to whitespace as unset, which is what an empty
// value in a docker-compose file or CI secret usually means.
func lookup(key string) (string, bool) {
	raw, ok := os.LookupEnv(key)
	if !ok {
		return "", false
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false
	}
	return trimmed, true
}
