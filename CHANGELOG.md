# 更新日志

本仓库基于 [wux1an/wxapkg](https://github.com/wux1an/wxapkg) 提交 `bae9b0f`（v2.0.1）修改。

## v2.1.1

- 小程序名称在线查询改为读取微信官方页面 `mp.weixin.qq.com/mp/waerrpage`，可获取正式名称、简介、头像。
- 移除 kainy.cn 第三方接口：该接口被 Cloudflare 拦截，实际使用中查询全部失败。

## v2.1.0

### 新增

- 列表新增“名称”列：扫描完成后后台并发查询（最多 4 个并发），不阻塞列表显示。
- 在线查询失败时，从包内 `/app-config.json`、`/app.json` 读取 `navigationBarTitleText`，以斜体显示。
- 查询结果缓存到 `%APPDATA%\wxapkg-gui\appinfo-cache.json`（其他系统为用户配置目录）。
- 搜索框支持按名称搜索。

### 修复

- 解包时任一文件写入失败导致工作协程持锁返回，整个解包永久卡死。
- 目录穿越：路径校验只用 `strings.HasPrefix`，恶意包可写到输出目录的同级目录；改为 `filepath.Rel` 校验，并要求 `SavePath` 非空、转成绝对路径。
- 包内 `offset + size` 未校验（`uint32` 相加还可能溢出），构造的包会导致程序闪退。
- 加密文件小于 1030 字节时解密切片越界闪退。
- 解析索引时 `binary.Read`、`io.ReadAtLeast` 错误被忽略，文件截断时静默读到错误数据。
- 重名文件第 3 个被命名为 `a-2-1.txt`，改为 `a-1.txt`、`a-2.txt` 依次递增。
- 前端读取进度时与解包协程同时读写同一对象（数据竞争），改为存储进度快照。
- 删除 `frontend/src/vite-env.d.ts` 中语法错误、引用不存在路径的 `WailsBindings` 声明。

### 构建

- 版本号改为 v2.1.0。
- Release 工作流中 Wails CLI 固定为 `v2.12.0`（原为 `@latest`），与 `go.mod` 保持一致。
