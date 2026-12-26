package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"tally/internal/version"
)

type CheckResult struct {
	CurrentVersion string `json:"current_version"`
	LatestVersion  string `json:"latest_version"`
	HasUpdate      bool   `json:"has_update"`
	Repo           string `json:"repo"`
	ReleaseURL     string `json:"release_url"`
	DownloadURL    string `json:"download_url"`
	AssetName      string `json:"asset_name"`
	ChecksumURL    string `json:"checksum_url,omitempty"`
	ReleaseNotes   string `json:"release_notes"`
	PublishedAt    string `json:"published_at"`
	CheckedAt      string `json:"checked_at"`
	CanSelfUpdate  bool   `json:"can_self_update"`
	Error          string `json:"error,omitempty"`
}

type Checker struct {
	Client   *http.Client
	APIBase  string // default https://api.github.com
	Repo     string
	Current  string
	CacheTTL time.Duration

	mu        sync.Mutex
	cached    *CheckResult
	cachedAt  time.Time
}

func NewChecker() *Checker {
	return &Checker{
		Client:   &http.Client{Timeout: 12 * time.Second},
		APIBase:  "https://api.github.com",
		Repo:     version.EffectiveRepo(),
		Current:  version.Version,
		CacheTTL: time.Hour,
	}
}

func (c *Checker) repo() string {
	if strings.TrimSpace(c.Repo) != "" {
		return strings.TrimSpace(c.Repo)
	}
	return version.EffectiveRepo()
}

func (c *Checker) current() string {
	if strings.TrimSpace(c.Current) != "" {
		return strings.TrimSpace(c.Current)
	}
	return version.Version
}

func (c *Checker) apiBase() string {
	if strings.TrimSpace(c.APIBase) != "" {
		return strings.TrimRight(strings.TrimSpace(c.APIBase), "/")
	}
	return "https://api.github.com"
}

func (c *Checker) httpClient() *http.Client {
	if c.Client != nil {
		return c.Client
	}
	return &http.Client{Timeout: 12 * time.Second}
}

// ExpectedAssetName returns the binary filename published in GitHub Releases for the current OS/arch.
func ExpectedAssetName(goos, goarch string) string {
	name := fmt.Sprintf("tally-%s-%s", goos, goarch)
	if goos == "windows" {
		name += ".exe"
	}
	return name
}

// Check queries GitHub Releases API (with in-memory TTL cache unless force is true).
func (c *Checker) Check(ctx context.Context, force bool) CheckResult {
	ttl := c.CacheTTL
	if ttl <= 0 {
		ttl = time.Hour
	}

	c.mu.Lock()
	if !force && c.cached != nil && time.Since(c.cachedAt) < ttl {
		res := *c.cached
		c.mu.Unlock()
		return res
	}
	c.mu.Unlock()

	repo := c.repo()
	cur := c.current()
	res := CheckResult{
		CurrentVersion: cur,
		Repo:           repo,
		ReleaseURL:     "https://github.com/" + repo + "/releases",
		CheckedAt:      time.Now().Format("2006-01-02 15:04"),
		CanSelfUpdate:  canSelfUpdateRuntime(),
	}

	endpoint := fmt.Sprintf("%s/repos/%s/releases/latest", c.apiBase(), repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Tally/"+cur)
	if tok := strings.TrimSpace(os.Getenv("TALLY_GITHUB_TOKEN")); tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}

	resp, err := c.httpClient().Do(req)
	if err != nil {
		res.Error = "无法连接 GitHub Releases: " + err.Error()
		return res
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode == http.StatusNotFound {
		res.LatestVersion = cur
		res.HasUpdate = false
		res.Error = "仓库尚未发布 GitHub Release"
		c.storeCache(res)
		return res
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		res.Error = fmt.Sprintf("GitHub API 返回 HTTP %d", resp.StatusCode)
		return res
	}

	var rel struct {
		TagName     string `json:"tag_name"`
		HTMLURL     string `json:"html_url"`
		Body        string `json:"body"`
		PublishedAt string `json:"published_at"`
		Assets      []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &rel); err != nil {
		res.Error = "解析 GitHub Release 失败: " + err.Error()
		return res
	}

	res.LatestVersion = strings.TrimSpace(rel.TagName)
	if rel.HTMLURL != "" {
		res.ReleaseURL = rel.HTMLURL
	}
	res.ReleaseNotes = trimRunes(strings.TrimSpace(rel.Body), 1200)
	res.PublishedAt = rel.PublishedAt
	res.HasUpdate = CompareVersions(res.LatestVersion, cur) > 0

	wantAsset := ExpectedAssetName(runtime.GOOS, runtime.GOARCH)
	for _, a := range rel.Assets {
		if a.Name == wantAsset {
			res.AssetName = a.Name
			res.DownloadURL = a.BrowserDownloadURL
		}
		if a.Name == "checksums.txt" {
			res.ChecksumURL = a.BrowserDownloadURL
		}
	}

	c.storeCache(res)
	return res
}

func (c *Checker) storeCache(res CheckResult) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cp := res
	c.cached = &cp
	c.cachedAt = time.Now()
}

// Apply downloads the verified release binary from GitHub and atomically replaces the current executable.
func (c *Checker) Apply(ctx context.Context) (CheckResult, error) {
	res := c.Check(ctx, true)
	if res.Error != "" {
		return res, fmt.Errorf("%s", res.Error)
	}
	if !res.HasUpdate {
		return res, fmt.Errorf("当前已是最新版本 (%s)", res.CurrentVersion)
	}
	if res.DownloadURL == "" {
		return res, fmt.Errorf("未在最新 Release 中找到适配当前平台 (%s/%s) 的二进制包，请前往 GitHub Release 手动下载", runtime.GOOS, runtime.GOARCH)
	}
	if !isAllowedGitHubURL(res.DownloadURL, c.apiBase()) {
		return res, fmt.Errorf("拒绝从非受信任来源下载 OTA 文件")
	}

	exePath, err := os.Executable()
	if err != nil {
		return res, fmt.Errorf("无法定位当前可执行文件: %w", err)
	}
	exePath, err = filepath.EvalSymlinks(exePath)
	if err != nil {
		return res, fmt.Errorf("解析可执行文件路径失败: %w", err)
	}
	if !canSelfUpdatePath(exePath) {
		return res, fmt.Errorf("当前以临时构建模式（如 go run）运行，请前往 GitHub Release 下载二进制更新")
	}

	// Download binary into a temp file in the same directory so os.Rename is atomic.
	dir := filepath.Dir(exePath)
	tmpFile, err := os.CreateTemp(dir, ".tally-ota-*.tmp")
	if err != nil {
		return res, fmt.Errorf("无法在程序目录写入临时文件（请检查目录权限）: %w", err)
	}
	tmpPath := tmpFile.Name()
	cleanup := true
	defer func() {
		_ = tmpFile.Close()
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	dlClient := &http.Client{Timeout: 120 * time.Second}
	if c.Client != nil {
		dlClient = c.Client
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, res.DownloadURL, nil)
	if err != nil {
		return res, err
	}
	req.Header.Set("User-Agent", "Tally/"+res.CurrentVersion)
	resp, err := dlClient.Do(req)
	if err != nil {
		return res, fmt.Errorf("下载更新包失败: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return res, fmt.Errorf("下载更新包失败: HTTP %d", resp.StatusCode)
	}

	hasher := sha256.New()
	if _, err := io.Copy(io.MultiWriter(tmpFile, hasher), io.LimitReader(resp.Body, 128<<20)); err != nil {
		return res, fmt.Errorf("写入更新包失败: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return res, err
	}

	// Verify SHA-256 if checksums.txt is published in the same release.
	if res.ChecksumURL != "" && isAllowedGitHubURL(res.ChecksumURL, c.apiBase()) {
		expectedHash, err := fetchExpectedChecksum(ctx, dlClient, res.ChecksumURL, res.AssetName)
		if err != nil {
			return res, fmt.Errorf("校验 checksums.txt 失败: %w", err)
		}
		if expectedHash != "" {
			gotHash := hex.EncodeToString(hasher.Sum(nil))
			if !strings.EqualFold(gotHash, expectedHash) {
				return res, fmt.Errorf("SHA-256 校验不匹配（期望 %s，实际 %s），已中止更新", expectedHash, gotHash)
			}
		}
	}

	if err := os.Chmod(tmpPath, 0o755); err != nil {
		return res, fmt.Errorf("设置执行权限失败: %w", err)
	}
	if err := os.Rename(tmpPath, exePath); err != nil {
		return res, fmt.Errorf("替换可执行文件失败: %w", err)
	}
	cleanup = false
	return res, nil
}

func fetchExpectedChecksum(ctx context.Context, client *http.Client, checksumURL, assetName string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, checksumURL, nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	for _, line := range strings.Split(string(b), "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) >= 2 {
			name := strings.TrimPrefix(fields[1], "*")
			name = filepath.Base(name)
			if name == assetName {
				return fields[0], nil
			}
		}
	}
	return "", nil
}

func isAllowedGitHubURL(raw string, apiBase string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	// Allow local test servers matching configured APIBase during unit tests.
	if baseURL, err := url.Parse(apiBase); err == nil && baseURL.Host != "" && u.Host == baseURL.Host {
		return true
	}
	if u.Scheme != "https" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "github.com" ||
		host == "objects.githubusercontent.com" ||
		host == "release-assets.githubusercontent.com" ||
		strings.HasSuffix(host, ".githubusercontent.com")
}

func canSelfUpdateRuntime() bool {
	if runtime.GOOS == "windows" {
		return false
	}
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	return canSelfUpdatePath(exe)
}

func canSelfUpdatePath(p string) bool {
	if runtime.GOOS == "windows" {
		return false
	}
	if strings.Contains(p, "go-build") {
		return false
	}
	return true
}

// CompareVersions compares two semver strings (with optional leading 'v').
// Returns 1 if a > b, -1 if a < b, 0 if equal.
func CompareVersions(a, b string) int {
	pa := parseSemver(a)
	pb := parseSemver(b)
	for i := 0; i < 3; i++ {
		if pa[i] > pb[i] {
			return 1
		}
		if pa[i] < pb[i] {
			return -1
		}
	}
	return 0
}

func parseSemver(s string) [3]int {
	s = strings.TrimSpace(strings.TrimPrefix(strings.ToLower(s), "v"))
	if idx := strings.IndexAny(s, "-+"); idx >= 0 {
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	var out [3]int
	for i := 0; i < len(parts) && i < 3; i++ {
		if n, err := strconv.Atoi(parts[i]); err == nil {
			out[i] = n
		}
	}
	return out
}

func trimRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}
