package api

import (
	"context"
	"crypto/subtle"
	"database/sql"
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"time"

	"tally/internal/auth"
	"tally/internal/db"
)

type ctxKey string

const (
	actorCtxKey   ctxKey = "tally_actor"
	sessionCtxKey ctxKey = "tally_session_id"
)

type AuthConfig struct {
	DB          *sql.DB
	AgentToken  string
	HumanToken  string
	Env2FA      string
	TrustProxy  bool
	RateLimiter *auth.RateLimiter
	NowFunc     func() time.Time
}

func (c AuthConfig) now() time.Time {
	if c.NowFunc != nil {
		return c.NowFunc()
	}
	return time.Now()
}

func ActorFromContext(ctx context.Context) db.Actor {
	if v, ok := ctx.Value(actorCtxKey).(db.Actor); ok {
		return v
	}
	return db.ActorHuman
}

func SessionIDFromContext(ctx context.Context) string {
	if v, ok := ctx.Value(sessionCtxKey).(string); ok {
		return v
	}
	return ""
}

// resolveTOTP returns active Base32 TOTP secret, whether 2FA is enabled, and whether enforced via env.
func resolveTOTP(conn *sql.DB, envSecret string) (secret string, enabled bool, fromEnv bool) {
	if s := strings.TrimSpace(envSecret); s != "" {
		return s, true, true
	}
	if en, ok, err := db.GetSetting(conn, "totp_enabled"); err == nil && ok && en == "1" {
		if sec, ok2, err2 := db.GetSetting(conn, "totp_secret"); err2 == nil && ok2 && strings.TrimSpace(sec) != "" {
			return strings.TrimSpace(sec), true, false
		}
	}
	return "", false, false
}

func ClientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if cf := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cf != "" {
			return cf
		}
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			parts := strings.Split(xff, ",")
			if len(parts) > 0 && strings.TrimSpace(parts[0]) != "" {
				return strings.TrimSpace(parts[0])
			}
		}
		if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
			return xri
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return r.RemoteAddr
}

func isSecureRequest(r *http.Request, trustProxy bool) bool {
	if r.TLS != nil {
		return true
	}
	if trustProxy {
		proto := strings.ToLower(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")))
		if proto == "https" {
			return true
		}
	}
	return false
}

func isPublicAPIPath(path string) bool {
	switch path {
	case "/api/health", "/api/auth/status", "/api/auth/login", "/api/auth/logout":
		return true
	default:
		return false
	}
}

// GuardMiddleware authenticates Human/AI requests and enforces hard AI guardrails at the HTTP boundary.
func GuardMiddleware(cfg AuthConfig, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Security baseline headers for UI responses.
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		w.Header().Set("Referrer-Policy", "same-origin")

		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		if isPublicAPIPath(r.URL.Path) {
			// Populate actor/session if a valid cookie exists so /api/auth/status knows.
			if c, err := r.Cookie(auth.SessionCookieName); err == nil {
				if sid, ok := auth.ValidateSession(cfg.DB, c.Value, cfg.now()); ok {
					ctx := context.WithValue(r.Context(), actorCtxKey, db.ActorHuman)
					ctx = context.WithValue(ctx, sessionCtxKey, sid)
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
			}
			next.ServeHTTP(w, r)
			return
		}

		actor := db.ActorHuman
		sessionID := ""
		authHeader := strings.TrimSpace(r.Header.Get("Authorization"))

		if strings.HasPrefix(authHeader, "Bearer ") {
			token := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer "))
			if cfg.AgentToken == "" {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "TALLY_AGENT_TOKEN is not configured"})
				return
			}
			if subtle.ConstantTimeCompare([]byte(token), []byte(cfg.AgentToken)) != 1 {
				writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid bearer token"})
				return
			}
			actor = db.ActorAI
		} else {
			_, totpEnabled, _ := resolveTOTP(cfg.DB, cfg.Env2FA)
			passwordEnabled := cfg.HumanToken != ""
			authRequired := totpEnabled || passwordEnabled

			if authRequired {
				authed := false
				if c, err := r.Cookie(auth.SessionCookieName); err == nil {
					if sid, ok := auth.ValidateSession(cfg.DB, c.Value, cfg.now()); ok {
						authed = true
						sessionID = sid
					}
				}
				if !authed && passwordEnabled && !totpEnabled {
					ht := strings.TrimSpace(r.Header.Get("X-Tally-Human-Token"))
					if ht != "" && subtle.ConstantTimeCompare([]byte(ht), []byte(cfg.HumanToken)) == 1 {
						authed = true
					}
				}
				if !authed {
					writeJSON(w, http.StatusUnauthorized, map[string]any{
						"error":         "authentication required",
						"auth_required": true,
					})
					return
				}
			} else {
				// Still attach sessionID if cookie happens to exist.
				if c, err := r.Cookie(auth.SessionCookieName); err == nil {
					if sid, ok := auth.ValidateSession(cfg.DB, c.Value, cfg.now()); ok {
						sessionID = sid
					}
				}
			}
		}

		// Hard AI Guardrails at the HTTP gateway boundary.
		if actor == db.ActorAI {
			if r.Method == http.MethodDelete {
				writeJSON(w, http.StatusForbidden, map[string]string{
					"error": "AI guardrail: DELETE operations are strictly forbidden for AI tokens",
				})
				return
			}
			if strings.HasPrefix(r.URL.Path, "/api/columns") && r.Method != http.MethodGet {
				writeJSON(w, http.StatusForbidden, map[string]string{
					"error": "AI guardrail: AI cannot create or modify board columns",
				})
				return
			}
			if strings.HasPrefix(r.URL.Path, "/api/settings") ||
				strings.HasPrefix(r.URL.Path, "/api/notify") ||
				strings.HasPrefix(r.URL.Path, "/api/auth") ||
				strings.HasPrefix(r.URL.Path, "/api/backup") ||
				strings.HasPrefix(r.URL.Path, "/api/update") ||
				strings.HasPrefix(r.URL.Path, "/api/ai") {
				writeJSON(w, http.StatusForbidden, map[string]string{
					"error": "AI guardrail: settings, notifications, auth, backups, updates, and AI helper are human-only",
				})
				return
			}
		}

		ctx := context.WithValue(r.Context(), actorCtxKey, actor)
		ctx = context.WithValue(ctx, sessionCtxKey, sessionID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
