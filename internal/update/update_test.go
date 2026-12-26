package update

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"v1.0.1", "v1.0.0", 1},
		{"v1.2.0", "v1.1.9", 1},
		{"v2.0.0", "v1.9.9", 1},
		{"v1.0.0", "v1.0.0", 0},
		{"1.0.0", "v1.0.0", 0},
		{"v1.0.0", "v1.0.1", -1},
	}
	for _, tc := range cases {
		if got := CompareVersions(tc.a, tc.b); got != tc.want {
			t.Fatalf("CompareVersions(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestCheckerDetectsUpdateAndAsset(t *testing.T) {
	wantAsset := ExpectedAssetName(runtime.GOOS, runtime.GOARCH)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/jefine/tally/releases/latest" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name":     "v1.1.0",
			"html_url":     "https://github.com/jefine/tally/releases/tag/v1.1.0",
			"body":         "## 更新内容\n- 新增 OTA 更新检测",
			"published_at": "2026-12-26T16:00:00Z",
			"assets": []map[string]any{
				{"name": wantAsset, "browser_download_url": "https://github.com/jefine/tally/releases/download/v1.1.0/" + wantAsset},
				{"name": "checksums.txt", "browser_download_url": "https://github.com/jefine/tally/releases/download/v1.1.0/checksums.txt"},
			},
		})
	}))
	defer srv.Close()

	ch := &Checker{
		Client:   srv.Client(),
		APIBase:  srv.URL,
		Repo:     "jefine/tally",
		Current:  "v1.0.0",
		CacheTTL: time.Minute,
	}
	res := ch.Check(context.Background(), true)
	if res.Error != "" {
		t.Fatalf("unexpected error: %s", res.Error)
	}
	if !res.HasUpdate || res.LatestVersion != "v1.1.0" {
		t.Fatalf("expected update to v1.1.0, got %+v", res)
	}
	if res.AssetName != wantAsset || res.DownloadURL == "" || res.ChecksumURL == "" {
		t.Fatalf("expected matched asset %s and checksums, got %+v", wantAsset, res)
	}
}
