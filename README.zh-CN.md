# Finallyshell

[English](README.md) · **简体中文**

Finallyshell 是面向 macOS、Windows 和 Linux 的原生 SSH 客户端。它沿用 FinalShell 的窗口布局：左侧查看服务器状态、切换会话，右侧运行终端，下方浏览远程文件。应用使用 Go 和 MyGo 构建，终端由 libghostty-vt 驱动，无需安装 Java。

![左侧是服务器监控和会话列表，右侧是终端及当前目录的远程文件](docs/screenshots/main-zh-CN.png)

## 安装

从[上游项目的 GitHub Releases](https://github.com/TooonyChen/finallyshell/releases/latest) 下载正式版。下文介绍的是当前源码的功能，已发布版本可能有所不同。

| 系统 | 安装包 |
| --- | --- |
| macOS | 根据芯片选择 `arm64`（Apple 芯片）或 `amd64`（Intel）的 `.dmg`，将应用拖入“应用程序” |
| Windows x64 | `.exe` 安装程序或免安装 `.zip` |
| Linux x64 / ARM64 | Debian、Ubuntu 可安装 `.deb`；其他发行版可解压 `.tar.gz`，运行 `sh install.sh` 安装到 `~/.local` |

首次打开时，macOS 可能要求在“系统设置 › 隐私与安全性”中选择“仍要打开”；Windows SmartScreen 可能提示安装程序未签名。请先确认下载来源。Linux 的托盘图标依赖 `libayatana-appindicator3`，持久保存密码需要支持 Secret Service 的密钥环。应用支持检查更新；使用 `.deb` 时请安装新版软件包。

## 第一次连接

1. 打开连接管理器（macOS：`Cmd+O`；Windows / Linux：`Ctrl+Shift+O`），新建 SSH 主机，填写地址、端口和用户名，选择密码、私钥或 SSH Agent 认证。
2. 双击主机打开会话。首次连接时与服务器管理员核对主机密钥指纹；之后连接会检查已记录的密钥。记住的密码和私钥口令保存在系统凭据库中，不写入 `hosts.json`。
3. 在终端切换目录，下方的 SFTP 文件面板可跟随当前目录。只想使用本机 Shell 时，点击「+」旁的终端按钮，无需创建 SSH 连接。

## 日常使用

| 任务 | 可以做什么 |
| --- | --- |
| 管理主机 | 用文件夹整理、搜索主机，或从 FinalShell、Xshell、SecureCRT、MobaXterm、SSH 配置、CSV 和 Excel 导入。其他客户端的加密密码不会导入。 |
| 通过代理连接 | 为主机配置 SOCKS5、HTTP 代理或多级跳板机；建立本地、远程或动态端口转发，在「隧道」页查看状态和流量。 |
| 操作终端 | 拖动纵向标签调整会话顺序，在同一 SSH 连接上分屏运行多个 Shell。命令输入框提供远程路径补全和历史记录，常用命令可保存为分组按钮。字体、配色、背景、编码和快捷键均可调整。 |
| 传输与编辑文件 | 拖入文件或目录即可上传；在传输队列查看进度、取消或重试。大量小文件可打包传输。双击远程文本文件即可编辑，保存时若远端已有改动会提示冲突。 |
| 排查 Linux 服务器 | 查看 CPU、内存、磁盘、网络和负载，筛选进程，检查监听端口与活动连接。监控读取远端 `/proc`，需要 Linux 主机并允许 SSH exec 通道。 |
| 跨设备使用 | 将连接与设置在本机加密后，同步到自己的 GitHub Gist、WebDAV 或 S3 兼容存储。界面支持中英文及明暗主题。 |

## 可选的 AI 助手

在「选项 › AI 助手」中填写 OpenAI 兼容端点、模型和 API Key，然后按 `Ctrl+Shift+I` 将当前分屏从 Shell 切换到 Agent。可以直接在终端提问；遇到命令错误时，也可以选择将最近的错误输出发给所配置的端点分析。

助手建议的命令可修改或拒绝，**只有批准后才会执行**。命令在独立进程中运行，因此其中的 `cd` 不会改变原 Shell 的目录；远程执行需要 SSH 主机允许 exec 通道。API Key 保存在系统凭据库，问答与执行结果留在终端滚动历史中。

![在终端询问「查看服务状态」后，Agent 展示建议脚本，等待用户执行、修改或拒绝](docs/screenshots/agent-approval-zh-CN.png)

## 从源码运行

在本仓库根目录使用 Go 1.27.3 或更高版本：

```bash
go tool mygo dev
```

首次运行会下载 libghostty-vt。要生成安装包，运行 `go tool mygo build`，产物位于 `build/<platform>/`。

## 文档与许可

- [功能手册](docs/zh-CN/features.md)：分屏、传输、监控及快捷键的详细用法。
- [配置说明](docs/zh-CN/configuration.md)：主机、设置与凭据的存储位置。
- [开发指南](docs/zh-CN/development.md) · [贡献指南](CONTRIBUTING.md) · [更新日志](CHANGELOG.md)

本项目公开源码，但不是 OSI 定义的开源软件。可按 PolyForm Noncommercial 1.0.0 用于非商业用途，或按 PolyForm Internal Use 1.0.0 在组织内部使用。商业分发需另行授权，完整条款见 [LICENSE](LICENSE)。
