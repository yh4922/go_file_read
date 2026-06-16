// Command preview-service runs the preview-link + frp-proxy service.
//
// It boots the SQLite store, starts the frpc subprocess (if enabled), and
// serves HTTP. On SIGINT/SIGTERM it tears frpc down cleanly.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"syscall"
	"time"

	"preview-service/internal/config"
	"preview-service/internal/frp"
	"preview-service/internal/model"
	"preview-service/internal/preview"
	"preview-service/internal/server"
	"preview-service/internal/store"
)

func main() {
	cfg, warns, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	for _, w := range warns {
		log.Printf("WARN: %s", w)
	}

	// Persist the local token so external tools (the skill, scripts) can read it.
	tokenPath := filepath.Join(cfg.DataDir, "local.token")
	if err := os.WriteFile(tokenPath, []byte(cfg.LocalToken), 0o600); err != nil {
		log.Printf("warn: cannot persist local token: %v", err)
	} else {
		log.Printf("local token written to %s", tokenPath)
	}

	st, err := store.Open(cfg.DBPath())
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	defer st.Close()

	rend, err := preview.New()
	if err != nil {
		log.Fatalf("preview renderer: %v", err)
	}

	fm := frp.New(cfg)

	// Start frpc with the current proxy list (self-proxy is auto-injected).
	if cfg.FRPEnabled {
		proxies, _ := st.ListProxies("")
		proxies = ensureSelfProxy(proxies, cfg.SelfSubdomain, cfg.Port)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		if err := fm.Start(ctx, proxies); err != nil {
			log.Printf("WARN: frpc not started: %v (running in local-only mode)", err)
		} else {
			log.Printf("frpc started; public URL: https://%s.%s", cfg.SelfSubdomain, cfg.BaseDomain)
		}
	} else {
		log.Printf("frp disabled — serving local previews only")
	}

	srv := server.New(cfg, st, rend, fm)
	httpSrv := &http.Server{
		Addr:    "0.0.0.0:" + strconv.Itoa(cfg.Port),
		Handler: srv.Handler(),
	}

	// Background expiry sweeper.
	go runExpirySweeper(st)

	// Signal handling for graceful shutdown.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Printf("shutting down…")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdownCtx)
		fm.Stop()
	}()

	log.Printf("preview-service listening on http://0.0.0.0:%d (admin: /admin, default pwd: %s)",
		cfg.Port, mask(cfg.AdminPassword))
	if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("http: %v", err)
	}
}

// runExpirySweeper deletes soft-expired links every hour so the table does not
// grow unbounded.
func runExpirySweeper(st *store.Store) {
	t := time.NewTicker(time.Hour)
	defer t.Stop()
	sweep := func() {
		if n, err := st.DeleteExpiredLinks(time.Now()); err != nil {
			log.Printf("expiry sweep error: %v", err)
		} else if n > 0 {
			log.Printf("expiry sweep removed %d link(s)", n)
		}
	}
	sweep() // run once at boot to clean a crash gap
	for range t.C {
		sweep()
	}
}

// ensureSelfProxy makes sure the service's own preview proxy is in the list and
// active. Mirrors server.withSelfProxy but lives here to avoid an import cycle
// (server imports store/model; main can use them directly).
func ensureSelfProxy(proxies []model.Proxy, name string, port int) []model.Proxy {
	for i, p := range proxies {
		if p.Name == name {
			proxies[i].Status = model.ProxyActive
			proxies[i].LocalIP = "127.0.0.1"
			proxies[i].LocalPort = port
			proxies[i].Subdomain = name
			return proxies
		}
	}
	return append(proxies, model.Proxy{
		Name:      name,
		LocalIP:   "127.0.0.1",
		LocalPort: port,
		Subdomain: name,
		Status:    model.ProxyActive,
	})
}

// mask returns a password with only its first char visible, for logging.
func mask(s string) string {
	if len(s) == 0 {
		return ""
	}
	out := []byte(s)
	for i := 1; i < len(out); i++ {
		out[i] = '*'
	}
	return string(out)
}
