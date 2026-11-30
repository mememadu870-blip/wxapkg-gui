# 开发说明与踩坑记录

## 目录结构

| 路径 | 说明 |
|---|---|
| `main.go` / `app.go` | Wails 入口和暴露给前端的方法（`AppService`） |
| `wechat/core.go` | 扫描、解析、解包 `.wxapkg` |
| `wechat/util.go` | 解密（PBKDF2 + AES-CBC + XOR，与 pc_wxapkg_decrypt 一致） |
| `wechat/info.go` | 小程序名称查询：在线查询、离线回退、本地缓存 |
| `frontend/src/App.vue` | 主界面 |
| `frontend/wailsjs/` | `wails build` / `wails dev` 自动生成的前端绑定，修改 `AppService` 后会重新生成 |

## 编译环境

| 组件 | 已验证版本 |
|---|---|
| Go | 1.25.5 |
| Node.js | 22 |
| Wails CLI | v2.12.0（与 `go.mod` 一致） |
| Linux 依赖 | `libgtk-3-dev`、`libwebkit2gtk-4.1-dev`、`pkg-config` |

## 发布流程

1. 修改 `main.go` 中的 `version` 和 `wails.json` 中的 `productVersion`。
2. 推送到 `main` 后打标签：`git tag -a v2.x.y -m "..." && git push origin v2.x.y`。
3. `.github/workflows/release.yml` 在推送 `v*` 标签时自动编译 Windows（UPX 压缩）和 macOS universal 版本，并创建 Release。

## 测试

```bash
go vet ./...
GOOS=windows go vet ./...
go test -race ./wechat/
```

## 踩坑记录

### 编译

- **Ubuntu 22.04 编译报找不到 `webkit2gtk-4.0`**：22.04 起只提供 WebKit2GTK 4.1，必须加 `-tags webkit2_41`。
- **Linux 交叉编译 Windows**：Windows 版不依赖 CGO，用 `CGO_ENABLED=0 wails build -platform windows/amd64` 即可，无需 MinGW。macOS 版只能在 Mac 上编译。
- **Wails 版本**：CLI 版本应与 `go.mod` 中的 `github.com/wailsapp/wails/v2` 一致，否则生成的绑定和运行时可能不匹配。
- **重新生成绑定会改文件权限**：`wails build` 生成的 `frontend/wailsjs` 文件可能变为可执行权限，提交前用 `chmod 644` 还原，避免无意义的 diff。
- **`vue-tsc` 报错不影响构建**：构建脚本不跑类型检查。目前仍有少量历史类型错误（如 `UnpackStatusType.Idle`、`PathScanResult`），与功能无关。

### 解包

- **持锁 `return` 导致死锁**：工作协程在 `hasError` 时持锁直接返回，其他协程和生产者永久阻塞。出错后应先解锁，再继续消费 channel 直到关闭，保证生产者不会卡住。
- **路径校验不能只用 `strings.HasPrefix`**：`/out_unpacked` 是 `/out` 的前缀，`../out_unpacked/x` 能绕过。应使用 `filepath.Rel` 并检查结果是否以 `..` 开头。
- **不能信任包头里的偏移和长度**：`offset + size` 要转成 `uint64` 再与文件长度比较，防止 `uint32` 溢出后通过校验。
- **加密包最小长度**：解密前需要至少 `1024 + 6` 字节（`V1MMWX` 头 + 1024 字节 AES 段）。

### 小程序名称

- **wxid 是小程序 AppID**：即 `wx` 开头的 18 位 ID，是公开信息，与个人微信号无关。
- **kainy.cn 接口不可用**：旧版 wxapkg 和 wedecode 使用的 `https://kainy.cn/api/weapp/info/` 在云服务器上被 Cloudflare 拦截（返回验证页），在用户的 Windows 家庭网络中查询也全部失败，v2.1.1 起已弃用。
- **微信官方页面可直接查名称**：`https://mp.weixin.qq.com/mp/waerrpage?type=upgrade&upgradetype=3&appid=<AppID>` 是“需要更新微信”的提示页，HTML 中包含：
  - 名称：`<h2 class="weui_msg_title">…</h2>`
  - 简介：`<p class="weui_msg_desc">…</p>`
  - 头像：`var headimg_url = "…"`

  普通浏览器 User-Agent 即可访问，无需登录或微信 UA。AppID 无效时返回极短的响应，不含标题。
- **其他官方页面不可用**：`/wxawap/waverifyinfo?action=get` 返回空内容；`waerrpage?type=offshelf` 只有模板，名称由 JS 填充。
- **导航栏标题不等于名称**：离线回退读取的 `navigationBarTitleText` 常见为“首页”、“uni-app”或为空，只能作参考，因此界面用斜体区分。
- **未采纳 wux1an/wxapkg PR #54 的实现**：它在扫描时同步解密每个包，并引入根据单个小程序配置生成的 1251 行结构体，其他小程序字段类型不同时会解析失败。本仓库只解析需要的标题字段，并且在后台异步查询。

### 分发

- **直接发送 `.exe` 可能被浏览器或聊天客户端拦截**：打包成 `.zip` 再分发。
- **UPX 压缩可能导致杀毒软件误报**：Release 中的 Windows 版经 UPX 压缩（沿用原项目流程）。被误报时可自行编译未压缩版本。
- **WebView2**：Windows 版依赖 WebView2 运行时，打开白屏时需安装。
