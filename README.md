# PortManager

Windows 端口查看与管理工具。A lightweight Windows desktop port manager built with Go.

PortManager 用来快速查看本机正在监听的端口，识别占用端口的进程，并在确认风险后处理不需要的服务。它更适合本机排查、开发环境清理和简单的端口占用诊断，不是服务器防火墙或安全扫描器。

当前版本：v1.1.1

## 功能

- 查看 TCP / UDP 监听端口
- 显示协议、端口、进程名和 PID
- 快速扫描重点风险端口
- 全面扫描所有监听端口
- 双击端口查看用途、连接数、建议和原因
- 关闭选中的端口占用进程
- 保护 Windows 系统关键端口，避免误关导致系统异常
- 关闭窗口后最小化到托盘
- 单实例运行，重复启动时恢复已有窗口
- 可设置开机自启动

## 安全说明

关闭端口的本质通常是结束占用该端口的进程。误关系统服务或正在使用的业务进程可能导致程序异常，甚至影响 Windows 本身。

PortManager 会阻止关闭部分 Windows 系统关键端口和系统进程，例如：

- 135 / 137 / 138 / 139 / 445
- System
- svchost
- lsass

对于普通空闲端口，PortManager 不会直接判断为“建议关闭”，而是提示你先确认进程用途。

## 扫描模式

### 快速扫描

检查需要重点关注的端口，包括高风险服务端口和 Windows 系统保护端口。适合快速判断当前机器有没有明显需要注意的监听项。

### 全面扫描

列出当前所有监听端口。适合完整排查端口占用情况。

## 使用方法

1. 双击 `run.bat` 启动。
2. 同意管理员权限提示。
3. 点击“快速扫描”或“全面扫描”。
4. 双击扫描结果查看详情。
5. 确认进程用途和建议原因后，再决定是否关闭端口。

## 系统要求

- Windows 10 / 11
- 建议管理员权限运行
- 源码构建需要 Go 1.25.5 或更高版本

## 源码构建

```powershell
go mod tidy
.\build_gui.bat
```

`build_gui.bat` 会嵌入图标和管理员权限 manifest。构建环境需要 `rsrc.exe` 或 `windres.exe`。

## 验证

```powershell
go test ./...
go vet ./...
```

## 项目结构

```text
PortManager/
├─ main.go
├─ build_gui.bat
├─ PortManager.rc
├─ PortManager.exe.manifest
├─ run.bat
├─ run.vbs
├─ go.mod
├─ internal/
│  ├─ core/
│  ├─ ui/
│  └─ util/
└─ dist/
```

## 参与贡献

提交规范、分支建议和本地验证流程见 [CONTRIBUTING.md](CONTRIBUTING.md)。

## 许可证

MIT，详见 [LICENSE](LICENSE)。
