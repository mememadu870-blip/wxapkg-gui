# wxapkg

> **免责声明**：此工具仅限于学习和研究软件内含的设计思想和原理，用户承担因使用此工具而导致的所有法律和相关责任！作者不承担任何法律责任！
>
> 本工具仅供学习研究小程序结构与前端安全，请勿用于侵权或非法用途。

> **说明**：本仓库是 [wux1an/wxapkg](https://github.com/wux1an/wxapkg) 的修改版本，原始代码版权归原作者 [@wux1an](https://github.com/wux1an) 所有。本仓库在原项目基础上修复了若干稳定性与安全问题，并新增了小程序名称显示功能（详见下文），完整提交历史已保留。原项目未附带开源许可证，如原作者对本仓库有任何异议，请提交 Issue，将第一时间处理或删除。

基于 [Wails](https://wails.io) 构建的微信小程序 (`.wxapkg`) 解密与解包桌面工具，支持 Windows 与 macOS。

![界面截图](assets/screenshot.png)

## ✨ 功能

- [x] 自动扫描微信小程序安装目录
- [x] 手动指定小程序文件、目录或安装目录
- [x] 解析并还原成小程序原始源码文件结构
- [x] 代码美化（JSON / HTML / JavaScript）
- [x] 显示小程序名称（在线查询 + 离线回退，支持按名称搜索）

### 小程序名称

扫描完成后，列表“名称”列会自动显示每个小程序的名称：

1. **在线查询**：使用小程序 AppID（即“小程序 ID”列中 `wx` 开头的 18 位 ID，与个人微信号无关）读取微信官方页面 `https://mp.weixin.qq.com/mp/waerrpage?type=upgrade&upgradetype=3&appid=<AppID>`，获取正式名称、简介和头像，鼠标悬停名称可查看简介。
2. **离线回退**：在线查询失败时，从小程序包内 `app-config.json` 读取导航栏标题（`navigationBarTitleText`），以*斜体*显示，仅供参考。
3. **本地缓存**：在线查询结果缓存在用户配置目录下的 `wxapkg-gui/appinfo-cache.json`（Windows 为 `%APPDATA%\wxapkg-gui\appinfo-cache.json`），下次无需重新查询。

> 在线查询只会把小程序 AppID 发送给微信官方服务器，不包含任何个人信息。

## 🔒 稳定性与安全修复

| 问题 | 修复前 | 修复后 |
|---|---|---|
| 写入失败后卡死 | 任一文件写入失败（磁盘满、权限、路径冲突）时解包永久卡住，只能重启 | 立即停止并在界面显示错误原因 |
| 目录穿越 | 前缀校验不严，恶意包可将文件写到输出目录的同级目录 | 基于 `filepath.Rel` 校验，越出输出目录即拒绝 |
| 偏移越界 | 构造的包中 `offset + size` 超出文件长度会导致程序闪退 | 解析阶段校验数据范围并报错 |
| 加密文件过短 | 小于 1030 字节的加密包导致闪退 | 解密前校验长度并报错 |
| 索引读取错误被忽略 | 文件截断时静默读到错误数据 | 报出具体出错的文件 |
| 重名文件命名 | 第 3 个重名文件被命名为 `a-2-1.txt` | 依次命名为 `a-1.txt`、`a-2.txt` |
| 进度数据竞争 | 前端读取进度与解包线程同时读写同一对象 | 前端读取进度快照 |

## ⚒️ 安装

从本仓库 [Releases](https://github.com/mememadu870-blip/wxapkg-gui/releases/latest) 下载对应平台的预编译版本（Windows 为 `wxapkg-gui-windows-x64.exe`，macOS 为 `wxapkg-gui-darwin.app.zip`），双击运行即可。原版可从原作者的 [Releases](https://github.com/wux1an/wxapkg/releases/latest) 下载。

## 📚 文档

- [更新日志](CHANGELOG.md)：本仓库各版本的修改内容
- [开发说明与踩坑记录](docs/DEVELOPMENT.md)：目录结构、编译环境、发布流程、问题排查经验

## 🛠️ 自行编译

环境安装

```bash
# 安装 Wails CLI（自动安装 Go 依赖）
go install github.com/wailsapp/wails/v2/cmd/wails@v2.12.0

# 安装前端依赖
cd frontend && npm install && cd ..
```

编译运行

```bash
wails build    # 构建到 build/bin/
wails dev      # 开发模式（热更新）
```

其他平台

```bash
# Linux（Ubuntu 22.04+，需先安装 libgtk-3-dev libwebkit2gtk-4.1-dev）
wails build -tags webkit2_41

# 在 Linux/macOS 上交叉编译 Windows x64 版本
CGO_ENABLED=0 wails build -platform windows/amd64
```

> Windows 版本依赖 WebView2 运行时（Win10/11 一般已自带），打开白屏时请安装 [WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/)。

## 🙏 致谢

- 原作者 [@wux1an](https://github.com/wux1an)：项目设计与绝大部分实现，原仓库 [wux1an/wxapkg](https://github.com/wux1an/wxapkg)
- 贡献者 [@airline233](https://github.com/airline233) 等原项目的所有贡献者
- [Wails](https://wails.io)、[PrimeVue](https://primevue.org) 等开源项目

## 🔗 参考

- 小程序解密: https://github.com/BlackTrace/pc_wxapkg_decrypt
- 小程序解包: [https://gist.github.com/Integ/bcac5c21de5ea3...](https://gist.github.com/Integ/bcac5c21de5ea35b63b3db2c725f07ad)
- 原理介绍: [https://misakikata.github.io/2021/03/%E5%BE%...](https://misakikata.github.io/2021/03/%E5%BE%AE%E4%BF%A1%E5%B0%8F%E7%A8%8B%E5%BA%8F%E8%A7%A3%E5%8C%85/)