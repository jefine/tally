package api

import (
	"fmt"
	"net/http"
	"time"

	"tally/internal/update"
)

func (s *Server) updater() *update.Checker {
	if s.Updater != nil {
		return s.Updater
	}
	return update.NewChecker()
}

func (s *Server) handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	force := r.URL.Query().Get("force") == "1" || r.URL.Query().Get("force") == "true"
	res := s.updater().Check(r.Context(), force)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleUpdateApply(w http.ResponseWriter, r *http.Request) {
	res, err := s.updater().Apply(r.Context())
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{
			"ok":          false,
			"error":       err.Error(),
			"release_url": res.ReleaseURL,
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":          true,
		"updated_to":  res.LatestVersion,
		"release_url": res.ReleaseURL,
		"restarting":  s.OnRestart != nil,
		"message":     fmt.Sprintf("已更新到 %s，服务即将自动退出重启（systemd 托管时会自动拉起新版本）。", res.LatestVersion),
	})
	if s.OnRestart != nil {
		go func() {
			time.Sleep(800 * time.Millisecond)
			s.OnRestart()
		}()
	}
}
