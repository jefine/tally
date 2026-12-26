package api

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"tally/internal/auth"
	"tally/internal/db"
)

func (s *Server) handleAuthStatus(w http.ResponseWriter, r *http.Request) {
	_, totpEnabled, totpFromEnv := resolveTOTP(s.DB, s.AuthCfg.Env2FA)
	passwordEnabled := s.AuthCfg.HumanToken != ""
	authRequired := totpEnabled || passwordEnabled
	sessionID := SessionIDFromContext(r.Context())
	authenticated := !authRequired || sessionID != ""

	if !authenticated && passwordEnabled && !totpEnabled {
		ht := strings.TrimSpace(r.Header.Get("X-Tally-Human-Token"))
		if ht != "" && subtle.ConstantTimeCompare([]byte(ht), []byte(s.AuthCfg.HumanToken)) == 1 {
			authenticated = true
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"auth_required":    authRequired,
		"authenticated":    authenticated,
		"totp_enabled":     totpEnabled,
		"totp_from_env":    totpFromEnv,
		"password_enabled": passwordEnabled,
		"session_id":       sessionID,
		"actor":            ActorFromContext(r.Context()),
	})
}

func (s *Server) handleAuthLogin(w http.ResponseWriter, r *http.Request) {
	ip := ClientIP(r, s.AuthCfg.TrustProxy)
	now := s.now()
	if s.RateLimiter != nil {
		if ok, retry := s.RateLimiter.Allow(ip, now); !ok {
			w.Header().Set("Retry-After", fmt.Sprintf("%d", retry))
			writeJSON(w, http.StatusTooManyRequests, map[string]any{
				"error":               fmt.Sprintf("尝试次数过多，请 %d 秒后再试", retry),
				"retry_after_seconds": retry,
			})
			return
		}
	}

	var body struct {
		Password string `json:"password"`
		Code     string `json:"code"`
		Label    string `json:"label"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	secret, totpEnabled, _ := resolveTOTP(s.DB, s.AuthCfg.Env2FA)
	passwordEnabled := s.AuthCfg.HumanToken != ""

	if !totpEnabled && !passwordEnabled {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "authenticated": true, "auth_required": false})
		return
	}

	if passwordEnabled {
		if subtle.ConstantTimeCompare([]byte(strings.TrimSpace(body.Password)), []byte(s.AuthCfg.HumanToken)) != 1 {
			if s.RateLimiter != nil {
				s.RateLimiter.RecordFailure(ip, now)
			}
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "口令错误"})
			return
		}
	}

	if totpEnabled {
		if !auth.VerifyTOTP(secret, body.Code, now) {
			if s.RateLimiter != nil {
				s.RateLimiter.RecordFailure(ip, now)
			}
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "6 位动态验证码无效或已过期"})
			return
		}
	}

	if s.RateLimiter != nil {
		s.RateLimiter.Reset(ip)
	}

	label := strings.TrimSpace(body.Label)
	if label == "" {
		label = summarizeUA(r.UserAgent())
	}
	rawTok, sess, err := auth.CreateSession(s.DB, label, ip, now)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	setSessionCookie(w, r, rawTok, s.AuthCfg.TrustProxy)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "authenticated": true, "session": sess})
}

func (s *Server) handleAuthLogout(w http.ResponseWriter, r *http.Request) {
	if sid := SessionIDFromContext(r.Context()); sid != "" {
		_ = auth.RevokeSession(s.DB, sid)
	}
	clearSessionCookie(w, r, s.AuthCfg.TrustProxy)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handle2FASetup(w http.ResponseWriter, r *http.Request) {
	_, _, fromEnv := resolveTOTP(s.DB, s.AuthCfg.Env2FA)
	if fromEnv {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "2FA 由环境变量 TALLY_2FA_SECRET 托管，无法在界面重置"})
		return
	}
	secret, err := auth.GenerateTOTPSecret()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if err := db.SetSetting(s.DB, "totp_pending_secret", secret); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	uri := auth.BuildOTPAuthURI("Tally", "owner", secret)
	svg, err := auth.RenderQRSVG(uri)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"secret":      secret,
		"otpauth_uri": uri,
		"qr_svg":      svg,
	})
}

func (s *Server) handle2FAConfirm(w http.ResponseWriter, r *http.Request) {
	_, _, fromEnv := resolveTOTP(s.DB, s.AuthCfg.Env2FA)
	if fromEnv {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "2FA 由环境变量托管"})
		return
	}
	pending, ok, err := db.GetSetting(s.DB, "totp_pending_secret")
	if err != nil || !ok || strings.TrimSpace(pending) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "请先点击生成 2FA 密钥"})
		return
	}
	var body struct {
		Code  string `json:"code"`
		Label string `json:"label"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	now := s.now()
	if !auth.VerifyTOTP(pending, body.Code, now) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "6 位验证码不匹配，请确认手机时间准确后重试"})
		return
	}
	if err := db.SetSetting(s.DB, "totp_secret", pending); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	_ = db.SetSetting(s.DB, "totp_enabled", "1")
	_ = db.DeleteSetting(s.DB, "totp_pending_secret")

	label := strings.TrimSpace(body.Label)
	if label == "" {
		label = summarizeUA(r.UserAgent())
	}
	rawTok, sess, err := auth.CreateSession(s.DB, label, ClientIP(r, s.AuthCfg.TrustProxy), now)
	if err == nil {
		setSessionCookie(w, r, rawTok, s.AuthCfg.TrustProxy)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "totp_enabled": true, "session": sess})
}

func (s *Server) handle2FADisable(w http.ResponseWriter, r *http.Request) {
	secret, enabled, fromEnv := resolveTOTP(s.DB, s.AuthCfg.Env2FA)
	if fromEnv {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "2FA 由环境变量 TALLY_2FA_SECRET 强制启用，无法在界面关闭"})
		return
	}
	if !enabled {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "totp_enabled": false})
		return
	}
	var body struct {
		Code string `json:"code"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if !auth.VerifyTOTP(secret, body.Code, s.now()) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "请提供有效的 6 位验证码以关闭 2FA"})
		return
	}
	_ = db.SetSetting(s.DB, "totp_enabled", "0")
	_ = db.DeleteSetting(s.DB, "totp_secret")
	_ = db.DeleteSetting(s.DB, "totp_pending_secret")
	_, _ = auth.RevokeAllSessions(s.DB, "")
	clearSessionCookie(w, r, s.AuthCfg.TrustProxy)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "totp_enabled": false})
}

func (s *Server) handleListSessions(w http.ResponseWriter, r *http.Request) {
	sessions, err := auth.ListSessions(s.DB, SessionIDFromContext(r.Context()), s.loc(), s.now())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": sessions})
}

func (s *Server) handleRevokeSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := auth.RevokeSession(s.DB, id); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	if id == SessionIDFromContext(r.Context()) {
		clearSessionCookie(w, r, s.AuthCfg.TrustProxy)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleRevokeAllSessions(w http.ResponseWriter, r *http.Request) {
	keepCurrent := r.URL.Query().Get("keep_current") == "1" || r.URL.Query().Get("keep_current") == "true"
	except := ""
	if keepCurrent {
		except = SessionIDFromContext(r.Context())
	}
	n, err := auth.RevokeAllSessions(s.DB, except)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if !keepCurrent {
		clearSessionCookie(w, r, s.AuthCfg.TrustProxy)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "revoked": n})
}

func setSessionCookie(w http.ResponseWriter, r *http.Request, rawTok string, trustProxy bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    rawTok,
		Path:     "/",
		MaxAge:   int(auth.SessionTTL.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isSecureRequest(r, trustProxy),
	})
}

func clearSessionCookie(w http.ResponseWriter, r *http.Request, trustProxy bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     auth.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   isSecureRequest(r, trustProxy),
	})
}

func summarizeUA(ua string) string {
	l := strings.ToLower(ua)
	osName := "未知设备"
	switch {
	case strings.Contains(l, "iphone"):
		osName = "iPhone"
	case strings.Contains(l, "ipad"):
		osName = "iPad"
	case strings.Contains(l, "android"):
		osName = "Android"
	case strings.Contains(l, "mac os"):
		osName = "macOS"
	case strings.Contains(l, "windows"):
		osName = "Windows"
	case strings.Contains(l, "linux"):
		osName = "Linux"
	}
	browser := ""
	switch {
	case strings.Contains(l, "edg/"):
		browser = "Edge"
	case strings.Contains(l, "chrome/"):
		browser = "Chrome"
	case strings.Contains(l, "firefox/"):
		browser = "Firefox"
	case strings.Contains(l, "safari/"):
		browser = "Safari"
	}
	if browser != "" {
		return osName + " · " + browser
	}
	return osName
}
