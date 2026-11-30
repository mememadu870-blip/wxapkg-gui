package wechat

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"html"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/pkg/errors"
)

const (
	AppInfoSourceOnline = "online"
	AppInfoSourceLocal  = "local"
)

type WxAppInfo struct {
	WxId          string `json:"wxid"`
	Name          string `json:"nickname"`
	Description   string `json:"description"`
	Avatar        string `json:"avatar"`
	PrincipalName string `json:"principal_name"`
	Source        string `json:"source"`
}

var appInfoCache = struct {
	sync.Mutex
	loaded bool
	data   map[string]WxAppInfo
}{data: map[string]WxAppInfo{}}

func appInfoCachePath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "wxapkg-gui", "appinfo-cache.json")
}

func cachedAppInfo(wxid string) (WxAppInfo, bool) {
	appInfoCache.Lock()
	defer appInfoCache.Unlock()
	if !appInfoCache.loaded {
		appInfoCache.loaded = true
		if p := appInfoCachePath(); p != "" {
			if data, err := os.ReadFile(p); err == nil {
				_ = json.Unmarshal(data, &appInfoCache.data)
			}
		}
	}
	info, ok := appInfoCache.data[wxid]
	return info, ok
}

func storeAppInfo(info WxAppInfo) {
	appInfoCache.Lock()
	defer appInfoCache.Unlock()
	appInfoCache.data[info.WxId] = info
	p := appInfoCachePath()
	if p == "" {
		return
	}
	data, err := json.MarshalIndent(appInfoCache.data, "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(p), 0700)
	_ = os.WriteFile(p, data, 0600)
}

// QueryAppInfo returns the mini program name, preferring the online lookup
// (cached on disk) and falling back to the title declared inside the package.
func QueryAppInfo(item WxapkgItem) WxAppInfo {
	wxid := item.WxId
	if !reWxId.MatchString(wxid) {
		wxid = item.EncryptKey
	}
	if reWxId.MatchString(wxid) {
		if info, ok := cachedAppInfo(wxid); ok {
			return info
		}
		if info, err := queryAppInfoOnline(wxid); err == nil {
			storeAppInfo(info)
			return info
		}
	}
	return WxAppInfo{WxId: wxid, Name: localAppTitle(item, wxid), Source: AppInfoSourceLocal}
}

var (
	reWeixinTitle   = regexp.MustCompile(`(?s)<h2 class="weui_msg_title">(.*?)</h2>`)
	reWeixinDesc    = regexp.MustCompile(`(?s)<p class="weui_msg_desc"[^>]*>(.*?)</p>`)
	reWeixinHeadImg = regexp.MustCompile(`var headimg_url = "([^"]*)"`)
)

// queryAppInfoOnline reads the name from WeChat's official mini program
// "update required" page, which embeds the nickname, description and avatar.
func queryAppInfoOnline(wxid string) (WxAppInfo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	url := "https://mp.weixin.qq.com/mp/waerrpage?type=upgrade&upgradetype=3&appid=" + wxid
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return WxAppInfo{}, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return WxAppInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return WxAppInfo{}, errors.Errorf("query app info failed: HTTP %d", resp.StatusCode)
	}
	page, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return WxAppInfo{}, err
	}

	info := WxAppInfo{WxId: wxid, Source: AppInfoSourceOnline}
	if m := reWeixinTitle.FindSubmatch(page); m != nil {
		info.Name = strings.TrimSpace(html.UnescapeString(string(m[1])))
	}
	if info.Name == "" {
		return WxAppInfo{}, errors.New("query app info failed: name not found")
	}
	if m := reWeixinDesc.FindSubmatch(page); m != nil {
		info.Description = strings.TrimSpace(html.UnescapeString(string(m[1])))
	}
	if m := reWeixinHeadImg.FindSubmatch(page); m != nil {
		info.Avatar = strings.Replace(string(m[1]), "http://", "https://", 1)
	}
	return info, nil
}

func localAppTitle(item WxapkgItem, wxid string) string {
	var files []string
	if item.IsDir {
		files, _ = ListFilesWithExtension(item.Location, ".wxapkg")
	} else {
		files = []string{item.Location}
	}
	// main package first, then larger packages
	sort.SliceStable(files, func(i, j int) bool {
		mi := strings.EqualFold(filepath.Base(files[i]), "__APP__.wxapkg")
		mj := strings.EqualFold(filepath.Base(files[j]), "__APP__.wxapkg")
		if mi != mj {
			return mi
		}
		return getPathSize(files[i]) > getPathSize(files[j])
	})

	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		if !(len(data) >= 14 && data[0] == 0xBE && data[13] == 0xED) {
			if wxid == "" {
				continue
			}
			if data, err = decryptWxapkgFile(wxid, data); err != nil {
				continue
			}
		}
		for _, name := range []string{"/app-config.json", "/app.json"} {
			if cfg, ok := readWxapkgEntry(data, name); ok {
				if title := titleFromAppConfig(cfg); title != "" {
					return title
				}
			}
		}
	}
	return ""
}

func titleFromAppConfig(data []byte) string {
	type window struct {
		NavigationBarTitleText string `json:"navigationBarTitleText"`
	}
	var cfg struct {
		Window window `json:"window"`
		Global struct {
			Window window `json:"window"`
		} `json:"global"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return ""
	}
	if t := strings.TrimSpace(cfg.Global.Window.NavigationBarTitleText); t != "" {
		return t
	}
	return strings.TrimSpace(cfg.Window.NavigationBarTitleText)
}

// readWxapkgEntry returns the content of a single file inside a decrypted wxapkg.
func readWxapkgEntry(data []byte, target string) ([]byte, bool) {
	if len(data) < 18 || data[0] != 0xBE || data[13] != 0xED {
		return nil, false
	}
	f := bytes.NewReader(data[14:])
	var count uint32
	if binary.Read(f, binary.BigEndian, &count) != nil || count > 102400 {
		return nil, false
	}
	for i := uint32(0); i < count; i++ {
		var nameLen, offset, size uint32
		if binary.Read(f, binary.BigEndian, &nameLen) != nil || nameLen > 1024 {
			return nil, false
		}
		name := make([]byte, nameLen)
		if _, err := io.ReadFull(f, name); err != nil {
			return nil, false
		}
		if binary.Read(f, binary.BigEndian, &offset) != nil || binary.Read(f, binary.BigEndian, &size) != nil {
			return nil, false
		}
		if string(name) == target {
			if uint64(offset)+uint64(size) > uint64(len(data)) {
				return nil, false
			}
			return data[offset : offset+size], true
		}
	}
	return nil, false
}
