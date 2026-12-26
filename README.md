# MyClient · Native client starter

一个不预设业务的原生多端客户端模板。桌面用 Go 和 MyGo 绘制 GPU 界面，独立进程提供本机健康检查。iOS 和 Android 分别使用 SwiftUI 和 Jetpack Compose。没有 Electron、WebView 或 Node 运行时。

## 快速开始 / Quick start

Go 1.27.3 · MyGo v1.0.0-beta.2。离线运行需要本机已有工具链和模块缓存。Windows PowerShell 先执行 `$env:CGO_ENABLED='0'; $env:GOPROXY='off'`，Bash 执行 `export CGO_ENABLED=0 GOPROXY=off`。

```sh
go run .
go run ./cmd/myclient-serve --addr 127.0.0.1:8787
```

两个入口可在独立终端运行。桌面用 ⌘/Ctrl+B 切换侧栏，⌘/Ctrl+, 打开设置，Esc 返回。偏好位于系统配置目录的 myclient/preferences.json，可通过 MYCLIENT_PREFS_PATH 覆盖。服务端用 GET /health 查看状态，Ctrl+C 退出。当前桌面独立运行，尚未连接守护进程。

## 验证 / Verify

```sh
gofmt -l .
go vet ./...
go build ./...
go test -v -count=1 ./...
```

[创建新产品](docs/BOOTSTRAP.md) · [跨 Agent 技能包](skill/native-client-starter/SKILL.md) · [架构](docs/ARCHITECTURE.md) · [设计系统](DESIGN.md) · [平台验收](docs/PARITY.md) · [iOS](mobile/ios/README.md) · [Android](mobile/android/README.md)

## 跨 Agent 技能安装 / Install as Agent Skill

运行一次即可将 `native-client-starter` 通过目录联接/软链接同步安装到本机已检测到的 Agent 技能目录（`.agents`、`.claude`、`.codex`、`.workbuddy`、`.dsh`、`.gemini` 等），一处维护、全工具生效：

```powershell
.\scripts\install-skill.ps1
```

```bash
bash scripts/install-skill.sh
```

移动端提供源码起点，签名和商店发布由产品自行配置。MIT，见 [LICENSE](LICENSE)。
