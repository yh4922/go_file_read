// Package config loads all service settings from environment variables.
package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config is the resolved service configuration.
type Config struct {
	// HTTP server
	Port          int
	BaseDomain    string // e.g. frp.yh.run; used to build public URLs
	PublicBaseURL string // e.g. https://preview-svc.frp.yh.run (computed)

	// Auth
	LocalToken    string // bearer token for local create APIs (set if empty)
	AdminPassword string // default 123456, overridable via DB on first run
	SessionSecret string // signing secret for admin session cookies

	// frpc
	FRPEnabled     bool
	FRPCBin        string // path to frpc binary
	FRPCServerAddr string
	FRPCServerPort int
	FRPCToken      string
	FRPCAdminPort  int // local frpc admin port (webServer.port)
	FRPCAdminUser  string
	FRPCAdminPwd   string

	// Self-proxy tunneled through frps so the service itself is publicly reachable
	SelfSubdomain string // e.g. preview-svc

	// Defaults
	DefaultExpireDays int
	DataDir           string
}

// Load reads the environment and returns a fully populated Config.
//
// Resolution order for each setting: real OS env var > .env file (next to the
// binary / cwd) > built-in default. This lets the operator ship a .env without
// polluting the global environment.
//
// Missing-but-required values are tolerated: when FRPEnabled is true but
// server connection info is missing, FRPEnabled is forced to false and a
// warning is returned via the second return value so callers can log it.
func Load() (*Config, []string, error) {
	warns := []string{}

	// Load .env if present. Values already set in the real env take precedence.
	if err := loadDotEnv(".env"); err != nil {
		warns = append(warns, "could not read .env: "+err.Error())
	}

	c := &Config{
		Port:              getenvInt("PORT", 8080),
		BaseDomain:        cleanDomain(os.Getenv("BASE_DOMAIN")),
		LocalToken:        os.Getenv("LOCAL_TOKEN"),
		AdminPassword:     getenvStr("ADMIN_PASSWORD", "123456"),
		FRPEnabled:        getenvBool("FRP_ENABLED", true),
		FRPCBin:           getenvStr("FRPC_BIN", frpcDefaultBin()),
		FRPCServerAddr:    os.Getenv("FRPC_SERVER_ADDR"),
		FRPCServerPort:    getenvInt("FRPC_SERVER_PORT", 7000),
		FRPCToken:         os.Getenv("FRPC_TOKEN"),
		FRPCAdminPort:     getenvInt("FRPC_ADMIN_PORT", 7400),
		FRPCAdminUser:     getenvStr("FRPC_ADMIN_USER", "admin"),
		FRPCAdminPwd:      getenvStr("FRPC_ADMIN_PWD", "preview-admin"),
		SelfSubdomain:     getenvStr("FRPC_SELF_SUBDOMAIN", "preview-svc"),
		DefaultExpireDays: getenvInt("DEFAULT_EXPIRE_DAYS", 7),
		DataDir:           getenvStr("DATA_DIR", filepath.Join(".", "data")),
	}

	// Auto-generate secrets that were not supplied.
	if c.LocalToken == "" {
		tok, err := randomToken(32)
		if err != nil {
			return nil, nil, fmt.Errorf("generate local token: %w", err)
		}
		c.LocalToken = tok
		warns = append(warns, "LOCAL_TOKEN not set — generated a random one; see data/local.token")
	}
	if c.SessionSecret == "" {
		sec, err := randomToken(48)
		if err != nil {
			return nil, nil, fmt.Errorf("generate session secret: %w", err)
		}
		c.SessionSecret = sec
	}

	// Downgrade to local-only mode if frps connection info is missing.
	if c.FRPEnabled {
		if c.FRPCServerAddr == "" || c.FRPCToken == "" || c.FRPCServerPort == 0 {
			c.FRPEnabled = false
			warns = append(warns, "FRP_ENABLED=true but FRPC_SERVER_ADDR / FRPC_SERVER_PORT / FRPC_TOKEN not all set — running in local-only mode (public URLs will not be reachable)")
		}
	}

	// Build the computed public base URL for the service itself.
	if c.BaseDomain != "" {
		c.PublicBaseURL = "https://" + c.SelfSubdomain + "." + c.BaseDomain
	}

	// Ensure data dir exists early so callers can drop files into it.
	if err := os.MkdirAll(c.DataDir, 0o755); err != nil {
		return nil, nil, fmt.Errorf("create data dir %q: %w", c.DataDir, err)
	}

	return c, warns, nil
}

// DBPath returns the SQLite database file location.
func (c *Config) DBPath() string { return filepath.Join(c.DataDir, "preview.db") }

// loadDotEnv parses a simple KEY=VALUE file and sets env vars that are not
// already present in the real environment. Supports quoted values and # comments.
func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // .env is optional
		}
		return err
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// Strip a leading "export ".
		line = strings.TrimPrefix(line, "export ")
		eq := strings.IndexByte(line, '=')
		if eq < 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		val := strings.TrimSpace(line[eq+1:])
		// Trim matching surrounding quotes.
		if len(val) >= 2 {
			if (val[0] == '"' && val[len(val)-1] == '"') ||
				(val[0] == '\'' && val[len(val)-1] == '\'') {
				val = val[1 : len(val)-1]
			}
		}
		// Real env wins: only set if unset.
		if _, present := os.LookupEnv(key); !present {
			_ = os.Setenv(key, val)
		}
	}
	return sc.Err()
}

// cleanDomain strips scheme + trailing slash from a domain value.
func cleanDomain(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimPrefix(s, "http://")
	return strings.TrimRight(s, "/")
}

func getenvStr(k, def string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return def
}

func getenvInt(k string, def int) int {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}

func getenvBool(k string, def bool) bool {
	if v := strings.ToLower(strings.TrimSpace(os.Getenv(k))); v != "" {
		switch v {
		case "1", "true", "yes", "on":
			return true
		case "0", "false", "no", "off":
			return false
		}
	}
	return def
}
