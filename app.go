package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/wux1an/wxapkg/wechat"
)

type AppService struct {
	ctx   context.Context
	items sync.Map // map[string]*wechat.WxapkgItem
}

func NewAppService() *AppService {
	return &AppService{}
}

func (a *AppService) startup(ctx context.Context) {
	a.ctx = ctx
}

// GetWxapkgItem returns the latest state of the item by UUID (push-pull pattern)
func (a *AppService) GetWxapkgItem(uuid string) *wechat.WxapkgItem {
	if val, ok := a.items.Load(uuid); ok {
		return val.(*wechat.WxapkgItem)
	}
	return nil
}

func (a *AppService) OpenDirectoryDialog(title string, root string) (string, error) {
	if _, err := os.Stat(root); os.IsNotExist(err) {
		root = ""
	}
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            title,
		DefaultDirectory: root,
	})
}

func (a *AppService) OpenFileDialog(title string, root string, filters []FileFilter) (string, error) {
	if _, err := os.Stat(root); os.IsNotExist(err) {
		root = ""
	}
	goFilters := make([]runtime.FileFilter, len(filters))
	for i, f := range filters {
		goFilters[i] = runtime.FileFilter{DisplayName: f.DisplayName, Pattern: f.Pattern}
	}
	return runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title:            title,
		DefaultDirectory: root,
		Filters:          goFilters,
	})
}

func (a *AppService) GetDefaultPaths() wechat.PathScanResult {
	return wechat.Platform.GetDefaultPaths()
}

func (a *AppService) ScanWxapkgItem(path string, scan bool) ([]wechat.WxapkgItem, error) {
	//return a.generateWxapkgItemDemo()
	return wechat.ScanWxapkgItem(path, scan)
}

func (a *AppService) generateWxapkgItemDemo() ([]wechat.WxapkgItem, error) {
	generateWxId := func() string {
		hexChars := "0123456789abcdef"
		id := "wx"
		for i := 0; i < 16; i++ {
			id += string(hexChars[rand.IntN(16)])
		}
		return id
	}

	items := make([]wechat.WxapkgItem, 10)
	startTime := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC).Unix()
	endTime := time.Date(2025, 12, 31, 23, 59, 59, 0, time.UTC).Unix()

	for i := 0; i < 10; i++ {
		wxId := generateWxId()
		location := filepath.Join("C:\\Users\\Example\\Documents\\WeChat Files\\Applet", wxId)

		randomTime := startTime + rand.Int64N(endTime-startTime)

		item := wechat.WxapkgItem{
			UUID:           fmt.Sprintf("demo-%d", i+1),
			WxId:           wxId,
			Location:       location,
			Size:           int64(rand.IntN(5*1024*1024) + 1024*1024),
			IsDir:          true,
			LastModifyTime: randomTime,
		}

		items[i] = item
	}

	slices.SortFunc(items, func(e wechat.WxapkgItem, e2 wechat.WxapkgItem) int {
		return (int)(e2.LastModifyTime - e.LastModifyTime)
	})

	items[0].UnpackStatus = wechat.StatusTypeFinished
	items[1].UnpackStatus = wechat.StatusTypeRunning

	return items, nil
}

func (a *AppService) QueryAppInfo(item wechat.WxapkgItem) wechat.WxAppInfo {
	return wechat.QueryAppInfo(item)
}

func (a *AppService) ClipboardSetText(text string) error {
	return runtime.ClipboardSetText(a.ctx, text)
}

func (a *AppService) UnpackWxapkgItem(item wechat.WxapkgItem, options wechat.UnpackOptions) {
	initial := item
	a.items.Store(item.UUID, &initial)
	ctx := a.ctx
	wechat.NewUnpacker(&item, &options).UnpackWithStatusCallback(func(item *wechat.WxapkgItem) {
		snapshot := *item
		a.items.Store(item.UUID, &snapshot)
		runtime.EventsEmit(ctx, "unpack:progress-changed", item.UUID)
	})
}

func (a *AppService) Version() string {
	return version
}

func (a *AppService) Github() string {
	return github
}

func (a *AppService) CheckForUpdate() {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	go func() {
		latestVersion, err := fetchLatestVersion(ctx)
		if err != nil {
			runtime.EventsEmit(ctx, "update:check-completed", map[string]string{
				"latestVersion": "",
				"error":         err.Error(),
			})
			return
		}
		runtime.EventsEmit(ctx, "update:check-completed", map[string]string{
			"latestVersion": latestVersion,
			"error":         "",
		})
	}()
}

func fetchLatestVersion(parent context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/mememadu870-blip/wxapkg-gui/releases/latest", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "wxapkg-gui/"+version)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub Releases request failed: %s", resp.Status)
	}

	var release struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&release); err != nil {
		return "", fmt.Errorf("decode GitHub release: %w", err)
	}
	newer, err := isNewerVersion(release.TagName, version)
	if err != nil {
		return "", err
	}
	if !newer {
		return "", nil
	}
	return release.TagName, nil
}

func isNewerVersion(candidate, current string) (bool, error) {
	candidateParts, candidatePrerelease, err := parseVersion(candidate)
	if err != nil {
		return false, err
	}
	currentParts, currentPrerelease, err := parseVersion(current)
	if err != nil {
		return false, err
	}

	for i := range candidateParts {
		if candidateParts[i] != currentParts[i] {
			return candidateParts[i] > currentParts[i], nil
		}
	}
	return currentPrerelease && !candidatePrerelease, nil
}

func parseVersion(raw string) ([3]uint64, bool, error) {
	var parts [3]uint64
	raw = strings.TrimPrefix(raw, "v")
	core, _, _ := strings.Cut(raw, "+")
	core, _, prerelease := strings.Cut(core, "-")
	segments := strings.Split(core, ".")
	if len(segments) != len(parts) {
		return parts, false, fmt.Errorf("invalid version %q", raw)
	}
	for i, segment := range segments {
		if segment == "" {
			return parts, false, fmt.Errorf("invalid version %q", raw)
		}
		value, err := strconv.ParseUint(segment, 10, 64)
		if err != nil {
			return parts, false, fmt.Errorf("invalid version %q: %w", raw, err)
		}
		parts[i] = value
	}
	return parts, prerelease, nil
}

func (a *AppService) OpenUrl(url string) error {
	runtime.BrowserOpenURL(a.ctx, url)
	return nil
}

func (a *AppService) OpenPath(path string) error {
	if path == "" {
		return errors.New("this path is empty")
	}
	var opener = map[string]string{
		"windows": "explorer",
		"darwin":  "open",
		"linux":   "xdg-open",
	}
	cmd, ok := opener[goruntime.GOOS]
	if !ok {
		return fmt.Errorf("unsupported OS: %s", goruntime.GOOS)
	}
	return exec.Command(cmd, path).Start()
}

func (a *AppService) ComputeSavePath(outputDir string, wxapkgPath string) string {
	absDir, err := filepath.Abs(outputDir)
	if err != nil {
		return outputDir
	}
	baseName := filepath.Base(wxapkgPath)
	ext := filepath.Ext(baseName)
	if ext != "" {
		baseName = baseName[:len(baseName)-len(ext)]
	}
	return filepath.Join(absDir, baseName+"_unpacked")
}

type FileFilter struct {
	DisplayName string
	Pattern     string
}

func (a *AppService) shutdown() {}

func (a *AppService) beforeClose() {}
