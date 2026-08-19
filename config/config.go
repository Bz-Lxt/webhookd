package config

import (
	"fmt"
	"os"
	"strings"
)

// Config is the resolved runtime configuration for a webhookd process.
// It is built from flags and environment, then Normalized before use.
type Config struct {
	// Dir is the data directory holding hook.sqlite and journal.wal.
	Dir string
	// Addr is the HTTP listen address, e.g. ":8080".
	Addr string
	// MaxPending caps the pending queue size; zero means default.
	MaxPending int
	// MaxRetries caps signature-mismatch attempts before a delivery is
	// marked failed; zero means default.
	MaxRetries int
}

// FromEnv overlays environment variables on base. Unknown variables are
// ignored so the process is robust to unrelated env.
func FromEnv(base Config) Config {
	p := envPrefix()
	if v := os.Getenv(p + "_DIR"); v != "" {
		base.Dir = v
	}
	if v := os.Getenv(p + "_ADDR"); v != "" {
		base.Addr = v
	}
	if v := os.Getenv(p + "_MAX_PENDING"); v != "" {
		base.MaxPending = atoiDefault(v, base.MaxPending)
	}
	if v := os.Getenv(p + "_MAX_RETRIES"); v != "" {
		base.MaxRetries = atoiDefault(v, base.MaxRetries)
	}
	return base
}

// Normalize fills defaults and validates the resolved configuration.
func Normalize(c Config) (Config, error) {
	if strings.TrimSpace(c.Dir) == "" {
		c.Dir = "data"
	}
	if strings.TrimSpace(c.Addr) == "" {
		c.Addr = ":8080"
	}
	if c.MaxPending <= 0 {
		c.MaxPending = 4096
	}
	if c.MaxRetries <= 0 {
		c.MaxRetries = 3
	}
	if !ValidDir(c.Dir) {
		return c, fmt.Errorf("invalid data dir %q", c.Dir)
	}
	if !ValidAddr(c.Addr) {
		return c, fmt.Errorf("invalid listen addr %q", c.Addr)
	}
	return c, nil
}

func envPrefix() string {
	return strings.ToUpper(strings.ReplaceAll("webhookd", "-", "_"))
}

func atoiDefault(s string, def int) int {
	s = strings.TrimSpace(s)
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return def
		}
		n = n*10 + int(r-'0')
	}
	if n == 0 {
		return def
	}
	return n
}
