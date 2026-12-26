package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"
	_ "time/tzdata"

	"tally/internal/api"
	"tally/internal/auth"
	"tally/internal/clock"
	"tally/internal/db"
	"tally/internal/notify"
	"tally/internal/update"
	"tally/internal/version"
	"tally/web"
)

func main() {
	host := envOr("TALLY_HOST", "127.0.0.1")
	port := envOr("TALLY_PORT", "8787")
	dbPath := envOr("TALLY_DB_PATH", "./tally.db")
	tz := envOr("TALLY_TZ", "Asia/Shanghai")
	backupDir := envOr("TALLY_BACKUP_DIR", "./backups")
	backupKeep := envInt("TALLY_BACKUP_KEEP", 14)
	trustProxy := envBool("TALLY_TRUST_PROXY", false)

	loc := clock.LoadLocation(tz)
	agentToken := resolveAgentToken()
	humanToken := strings.TrimSpace(os.Getenv("TALLY_HUMAN_TOKEN"))
	env2FA := strings.TrimSpace(os.Getenv("TALLY_2FA_SECRET"))

	conn, err := db.Open(dbPath, loc)
	if err != nil {
		log.Fatalf("init db failed: %v", err)
	}
	defer conn.Close()

	limiter := auth.NewRateLimiter(5, 15*time.Minute)
	dispatcher := notify.NewDispatcher()
	updater := update.NewChecker()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	authCfg := api.AuthConfig{
		DB:          conn,
		AgentToken:  agentToken,
		HumanToken:  humanToken,
		Env2FA:      env2FA,
		TrustProxy:  trustProxy,
		RateLimiter: limiter,
	}

	mux := http.NewServeMux()
	srv := &api.Server{
		DB:          conn,
		Loc:         loc,
		Dispatcher:  dispatcher,
		Updater:     updater,
		OnRestart:   func() { select { case stop <- syscall.SIGTERM: default: } },
		AuthCfg:     authCfg,
		BackupDir:   backupDir,
		BackupKeep:  backupKeep,
		RateLimiter: limiter,
	}
	srv.RegisterRoutes(mux)

	// Serve embedded offline-first PWA frontend.
	mux.Handle("GET /", http.FileServerFS(web.DistFS()))

	handler := api.GuardMiddleware(authCfg, mux)

	httpServer := &http.Server{
		Addr:              host + ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
	}

	schedCtx, cancelSched := context.WithCancel(context.Background())
	defer cancelSched()
	scheduler := &notify.Scheduler{
		DB:         conn,
		Loc:        loc,
		Dispatcher: dispatcher,
		Updater:    updater,
		BackupDir:  backupDir,
		BackupKeep: backupKeep,
	}
	go scheduler.Start(schedCtx)

	go func() {
		log.Printf("Tally %s listening on http://%s:%s (tz=%s)", version.Version, host, port, loc.String())
		log.Printf("SQLite DB: %s | Backups: %s (keep %d) | OTA Repo: %s", dbPath, backupDir, backupKeep, version.EffectiveRepo())
		log.Printf("Agent Bearer Token: %s", agentToken)
		if humanToken != "" {
			log.Printf("Human Password: enabled via TALLY_HUMAN_TOKEN")
		}
		if env2FA != "" {
			log.Printf("2FA TOTP: enabled via TALLY_2FA_SECRET")
		}
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-stop
	log.Println("Shutting down Tally...")
	cancelSched()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch v {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func resolveAgentToken() string {
	if v := strings.TrimSpace(os.Getenv("TALLY_AGENT_TOKEN")); v != "" {
		return v
	}
	const tokenFile = ".agent_token"
	if b, err := os.ReadFile(tokenFile); err == nil {
		if t := strings.TrimSpace(string(b)); t != "" {
			return t
		}
	}
	buf := make([]byte, 16)
	_, _ = rand.Read(buf)
	tok := "tally_" + hex.EncodeToString(buf)
	_ = os.WriteFile(tokenFile, []byte(tok+"\n"), 0o600)
	return tok
}
