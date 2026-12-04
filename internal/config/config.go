// Package config resolves process configuration from the environment.
// It fails closed for production-unsafe defaults and never logs secrets.
package config

import (
	"crypto/subtle"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"time"
)

type Token struct {
	ActorName string
	Role      string // owner | operator | viewer
	Secret    string
}

type Config struct {
	Env             string // dev | test | prod
	Addr            string
	DatabaseURL     string
	ArtifactDir     string
	WorkerIsolation string // local_vetted | none | hardware
	PythonBin       string
	Tokens          []Token
	MaxConcurrent   int
	TaskTimeout     time.Duration
	SchedulerTick   time.Duration
	LeaseTTL        time.Duration
	RetentionDays   int
	PublicURL       string
}

func Load() (Config, error) {
	c := Config{
		Env:             getenv("LAB_ENV", "dev"),
		Addr:            getenv("LAB_ADDR", "127.0.0.1:8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		ArtifactDir:     getenv("ARTIFACT_DIR", ".local/artifacts"),
		WorkerIsolation: getenv("WORKER_ISOLATION", "local_vetted"),
		PythonBin:       getenv("PYTHON_BIN", "python"),
		MaxConcurrent:   getenvInt("MAX_CONCURRENT_TASKS", 2),
		TaskTimeout:     time.Duration(getenvInt("TASK_TIMEOUT_SECONDS", 180)) * time.Second,
		SchedulerTick:   time.Duration(getenvInt("SCHEDULER_TICK_MS", 750)) * time.Millisecond,
		LeaseTTL:        time.Duration(getenvInt("LEASE_TTL_SECONDS", 300)) * time.Second,
		RetentionDays:   getenvInt("ARTIFACT_RETENTION_DAYS", 90),
		PublicURL:       getenv("PUBLIC_URL", "http://127.0.0.1:3000"),
	}
	if c.DatabaseURL == "" {
		if c.Env == "dev" || c.Env == "test" {
			c.DatabaseURL = "postgres://lab@127.0.0.1:55432/research?sslmode=disable"
		} else {
			return c, fmt.Errorf("DATABASE_URL is required outside dev/test")
		}
	}
	if c.Env != "dev" && c.Env != "test" && c.Env != "prod" {
		return c, fmt.Errorf("LAB_ENV must be dev, test or prod (got %q)", c.Env)
	}
	if strings.Contains(c.DatabaseURL, "sslmode=disable") && c.Env == "prod" {
		return c, fmt.Errorf("sslmode=disable is not permitted in production")
	}
	switch c.WorkerIsolation {
	case "local_vetted", "none", "hardware":
	default:
		return c, fmt.Errorf("WORKER_ISOLATION must be local_vetted, none or hardware")
	}
	if c.MaxConcurrent < 1 || c.MaxConcurrent > 32 {
		return c, fmt.Errorf("MAX_CONCURRENT_TASKS out of range")
	}

	// Dev tokens are opt-in. Production requires an explicit OIDC/gateway
	// integration that this build does not ship; refuse to start.
	if c.Env == "prod" {
		return c, fmt.Errorf("production auth is not implemented in this build; refusing unsafe start")
	}
	host, _, err := net.SplitHostPort(c.Addr)
	ip, ipErr := netip.ParseAddr(host)
	if err != nil || ipErr != nil || !ip.Unmap().IsLoopback() {
		return c, fmt.Errorf("LAB_ADDR must use a loopback IP address and port")
	}
	if t := os.Getenv("LAB_OWNER_TOKEN"); t != "" {
		c.Tokens = append(c.Tokens, Token{ActorName: "dev-owner", Role: "owner", Secret: t})
	}
	if t := os.Getenv("LAB_OPERATOR_TOKEN"); t != "" {
		c.Tokens = append(c.Tokens, Token{ActorName: "dev-operator", Role: "operator", Secret: t})
	}
	if t := os.Getenv("LAB_VIEWER_TOKEN"); t != "" {
		c.Tokens = append(c.Tokens, Token{ActorName: "dev-viewer", Role: "viewer", Secret: t})
	}
	if len(c.Tokens) == 0 {
		// Loopback-only development default. Never valid in prod (rejected
		// above). Documented in README and THREAT_MODEL.
		c.Tokens = []Token{{ActorName: "local-owner", Role: "owner", Secret: "local-dev-token"}}
	}
	return c, nil
}

// Authenticate compares a presented bearer token in constant time.
func (c Config) Authenticate(presented string) (Token, bool) {
	for _, t := range c.Tokens {
		if subtle.ConstantTimeCompare([]byte(t.Secret), []byte(presented)) == 1 {
			return t, true
		}
	}
	return Token{}, false
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getenvInt(k string, def int) int {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
