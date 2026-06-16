// Package frp manages the frpc subprocess, its TOML config, and hot-reloads
// the proxy list via frpc's local admin API.
//
// Lifecycle:
//  1. New() validates the config and computes paths.
//  2. Start() writes the initial frpc.toml and launches frpc as a child
//     process, with a watcher goroutine that restarts it on unexpected exit.
//  3. Reload() rewrites the toml from the current proxy list (read from the
//     store by the caller) and hits GET /api/reload on the admin port.
//  4. Stop() tears the process down.
package frp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/pelletier/go-toml/v2"

	"preview-service/internal/config"
	"preview-service/internal/model"
)

// Manager owns the frpc subprocess and config file.
type Manager struct {
	cfg    *config.Config
	logw   io.Writer
	logFile *os.File

	mu          sync.Mutex // serialises toml rewrite + reload
	cmd         *exec.Cmd
	cancelWatch context.CancelFunc
	stopping    bool
}

// New constructs a Manager. The frpc binary is not yet launched.
func New(cfg *config.Config) *Manager {
	return &Manager{cfg: cfg}
}

// frpcConfig mirrors the subset of frpc.toml we emit. We build it as a
// map[string]any and serialise with go-toml, which keeps nested keys like
// `webServer.addr` correct without manual indentation.
type frpcConfig struct {
	ServerAddr   string `toml:"serverAddr"`
	ServerPort   int    `toml:"serverPort"`
	LoginFailExit bool  `toml:"loginFailExit"`
	Auth         authSection `toml:"auth"`
	WebServer    webSection  `toml:"webServer"`
	Proxies      []proxySection `toml:"proxies"`
}

type authSection struct {
	Method string `toml:"method"`
	Token  string `toml:"token"`
}

type webSection struct {
	Addr     string `toml:"addr"`
	Port     int    `toml:"port"`
	User     string `toml:"user"`
	Password string `toml:"password"`
}

type proxySection struct {
	Name      string `toml:"name"`
	Type      string `toml:"type"`
	LocalIP   string `toml:"localIP"`
	LocalPort int    `toml:"localPort"`
	Subdomain string `toml:"subdomain"`
}

// Start writes the initial config and launches frpc. If FRPEnabled is false
// or the binary is missing, it returns nil (no-op) with a descriptive error
// when the binary is missing despite being enabled.
func (m *Manager) Start(ctx context.Context, proxies []model.Proxy) error {
	if !m.cfg.FRPEnabled {
		return nil
	}
	if _, err := exec.LookPath(m.cfg.FRPCBin); err != nil {
		return fmt.Errorf("frpc binary not found at %q: %w (build it from D:\\Project\\frp, see README)", m.cfg.FRPCBin, err)
	}

	// Open the persistent log file the subprocess writes to.
	logPath := filepath.Join(m.cfg.DataDir, "frpc.log")
	lf, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return fmt.Errorf("open frpc.log: %w", err)
	}
	m.logFile = lf
	m.logw = lf

	if err := m.writeConfig(proxies); err != nil {
		return err
	}

	if err := m.spawn(ctx); err != nil {
		return err
	}
	return nil
}

// spawn launches the frpc process and starts the exit-watcher goroutine.
func (m *Manager) spawn(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, m.cfg.FRPCBin, "-c", m.configPath())
	cmd.Stdout = m.logw
	cmd.Stderr = m.logw
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start frpc: %w", err)
	}
	m.cmd = cmd

	watchCtx, cancel := context.WithCancel(context.Background())
	m.cancelWatch = cancel
	go m.watch(watchCtx)
	return nil
}

// watch restarts frpc after an unexpected exit using exponential backoff.
func (m *Manager) watch(ctx context.Context) {
	const (
		minBackoff = 2 * time.Second
		maxBackoff = 30 * time.Second
	)
	backoff := minBackoff
	for {
		cmd := m.cmd
		if cmd == nil {
			return
		}
		err := cmd.Wait()

		m.mu.Lock()
		stopping := m.stopping
		m.mu.Unlock()
		if stopping {
			return
		}

		fmt.Fprintf(m.logw, "[preview-service] frpc exited: %v; restarting in %s\n", err, backoff)

		select {
		case <-ctx.Done():
			return
		case <-time.After(backoff):
		}

		backoff *= 2
		if backoff > maxBackoff {
			backoff = maxBackoff
		}

		// Re-launch. On success reset the backoff.
		newCmd := exec.CommandContext(ctx, m.cfg.FRPCBin, "-c", m.configPath())
		newCmd.Stdout = m.logw
		newCmd.Stderr = m.logw
		if err := newCmd.Start(); err != nil {
			fmt.Fprintf(m.logw, "[preview-service] frpc restart failed: %v\n", err)
			continue
		}
		m.mu.Lock()
		m.cmd = newCmd
		m.mu.Unlock()
		backoff = minBackoff
	}
}

// Reload rewrites the toml from the given proxy list and asks frpc to reload
// via its admin API. The caller is responsible for ordering (e.g. passing only
// active proxies).
func (m *Manager) Reload(proxies []model.Proxy) error {
	if !m.cfg.FRPEnabled {
		return errors.New("frp is disabled")
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := m.writeConfig(proxies); err != nil {
		return err
	}
	return m.callReload()
}

// Stop terminates frpc. On unix it sends SIGTERM first and waits up to 3s for
// a clean exit before falling back to SIGKILL; on Windows only Kill is used
// (no equivalent of SIGTERM). The watch goroutine and log file are torn down.
func (m *Manager) Stop() {
	m.mu.Lock()
	m.stopping = true
	cmd := m.cmd
	cancel := m.cancelWatch
	m.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if cmd != nil && cmd.Process != nil {
		m.terminateProcess(cmd.Process)
	}
	if m.logFile != nil {
		_ = m.logFile.Close()
	}
}

// terminateProcess sends SIGTERM where supported and waits; otherwise kills.
// We avoid importing syscall directly here so the file compiles unchanged on
// every platform — unix.Signal is resolved via the syscall package only on
// GOOS=unix (see signal_unix.go / signal_windows.go).
func (m *Manager) terminateProcess(p *os.Process) {
	if sig := gracefulSignal(); sig != nil {
		if err := p.Signal(sig); err == nil {
			// Wait up to 3s for the process to exit on its own.
			done := make(chan struct{})
			go func() { _, _ = p.Wait(); close(done) }()
			select {
			case <-done:
				return
			case <-time.After(3 * time.Second):
			}
		}
	}
	_ = p.Kill()
	_, _ = p.Wait()
}

// ----- internals -----

func (m *Manager) configPath() string { return filepath.Join(m.cfg.DataDir, "frpc.toml") }

func (m *Manager) writeConfig(proxies []model.Proxy) error {
	cfg := frpcConfig{
		ServerAddr:   m.cfg.FRPCServerAddr,
		ServerPort:   m.cfg.FRPCServerPort,
		LoginFailExit: false,
		Auth: authSection{
			Method: "token",
			Token:  m.cfg.FRPCToken,
		},
		WebServer: webSection{
			Addr:     "127.0.0.1",
			Port:     m.cfg.FRPCAdminPort,
			User:     m.cfg.FRPCAdminUser,
			Password: m.cfg.FRPCAdminPwd,
		},
	}
	for _, p := range proxies {
		if p.Status != model.ProxyActive {
			continue
		}
		cfg.Proxies = append(cfg.Proxies, proxySection{
			Name:      p.Name,
			Type:      "http",
			LocalIP:   p.LocalIP,
			LocalPort: p.LocalPort,
			Subdomain: p.Subdomain,
		})
	}

	var buf bytes.Buffer
	enc := toml.NewEncoder(&buf)
	enc.SetArraysMultiline(true)
	if err := enc.Encode(cfg); err != nil {
		return fmt.Errorf("marshal frpc.toml: %w", err)
	}

	// Atomic write: temp file + rename.
	final := m.configPath()
	tmp := final + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write frpc.toml.tmp: %w", err)
	}
	if err := os.Rename(tmp, final); err != nil {
		return fmt.Errorf("rename frpc.toml: %w", err)
	}
	return nil
}

func (m *Manager) callReload() error {
	// frpc reload is a GET on /api/reload guarded by basic auth sourced from
	// the webServer.* keys we wrote into the config.
	url := fmt.Sprintf("http://127.0.0.1:%d/api/reload?strictConfig=false", m.cfg.FRPCAdminPort)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.SetBasicAuth(m.cfg.FRPCAdminUser, m.cfg.FRPCAdminPwd)

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("reload request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("frpc reload returned %d: %s", resp.StatusCode, string(body))
	}
	return nil
}
