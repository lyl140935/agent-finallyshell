# Finallyshell

**简体中文** · [English](README.md) · [下载](https://github.com/TooonyChen/finallyshell/releases/latest) · [功能手册](docs/zh-CN/features.md)

Finallyshell 是一款**在 SSH 终端里内置 AI Agent 的桌面客户端**。遇到不熟悉的命令，不必离开当前分屏：按 `Ctrl+Shift+I`，用自己的话描述想查什么。Agent 可以解释问题，也可以给出脚本；**你看过并批准后，建议的命令才会运行。**

![在终端里询问「查看服务状态」，审阅 Agent 给出的脚本，选择执行、修改或拒绝](docs/screenshots/agent-approval-zh-CN.png)

## 在终端里使用 Agent

首次使用时，在「选项 › AI 助手」中填写 OpenAI 兼容端点、模型和 API Key。密钥保存在系统凭据库；不配置 Agent 也能正常使用 SSH。

![AI 助手设置：自选 API 端点、模型和密钥](docs/screenshots/agent-settings-zh-CN.png)

| 场景 | 怎么用 |
| --- | --- |
| 想检查服务，又不确定用什么命令 | 切到 Agent，输入「怎么查看 nginx 最近 10 分钟的错误日志？」。如果回复里有命令，先核对服务名和时间范围；可以修改后再执行，也可以拒绝。 |
| 命令刚报错 | Shell 提示可分析错误时，由你决定是否把最近的错误输出发给配置的模型端点，不必复制整屏日志。 |
| 想根据执行结果继续排查 | 命令执行完成后，Agent 会把实际执行的命令、退出码和输出发给同一端点继续分析。如果它建议下一条命令，仍需再次批准。 |

按 `Ctrl+Shift+I` 可回到原 Shell，问答和执行结果留在同一份终端历史里。「开启新会话」只重置模型对话，不清除终端历史。通过 SSH 执行建议命令需要主机允许 exec 通道；命令在独立进程中运行，因此其中的 `cd` 不会改变原 Shell 的目录。

## 安装

到[上游发布页](https://github.com/TooonyChen/finallyshell/releases/latest)选择适合系统的安装包。下图和后文对应当前源码，正式版的界面和功能可能略有不同。

| 平台 | 选择与安装 |
| --- | --- |
| macOS | Apple 芯片选 `arm64.dmg`，Intel 选 `amd64.dmg`，把应用拖到“应用程序”。 |
| Windows x64 | 用 `.exe` 安装，或将便携 `.zip` 解压后运行。 |
| Linux x64 / ARM64 | Debian、Ubuntu 用 `.deb`；其他发行版解压 `.tar.gz` 后运行 `sh install.sh`，安装至 `~/.local`。 |

macOS 或 Windows 可能在首次运行时提示应用未公证或未签名，请先核对下载来源。Linux 使用托盘图标需要 `libayatana-appindicator3`，跨重启记住密码需要 Secret Service 密钥环。`.deb` 安装请通过安装新版软件包更新。

## 连接第一台服务器

打开连接管理器（macOS 用 `Cmd+O`，Windows / Linux 用 `Ctrl+Shift+O`），新建主机，填写地址、端口和用户名。可以用密码、私钥文件或 SSH Agent 登录。双击主机后，首次连接需核对主机密钥指纹；记住的密码和私钥口令保存在系统凭据库，而不是主机配置文件里。

![连接管理器中按文件夹组织的主机](docs/screenshots/connection-manager-zh-CN.png)

- **已有主机列表？** 可从 FinalShell、Xshell、SecureCRT、MobaXterm、`~/.ssh/config`、CSV 或 Excel [导入连接](docs/screenshots/import-finalshell-zh-CN.png)。其他客户端的加密密码不会一并导入。之后可在[快速连接页](docs/screenshots/quick-connect-zh-CN.png)再次打开主机，也可直接使用左侧的[连接树](docs/screenshots/connections-zh-CN.png)。
- **服务器在内网？** 可为主机设置 [SOCKS5、HTTP 代理或跳板机](docs/screenshots/connection-proxy-zh-CN.png)，也可配置[本地、远程及动态转发](docs/screenshots/connection-tunnels-zh-CN.png)，连接后在「隧道」页检查状态。

## 在一次会话中完成工作

![主窗口：左侧是当前主机的监控和会话列表，右侧是终端与远程文件](docs/screenshots/main-zh-CN.png)

**运行命令。** 同一 SSH 连接可以分屏：一边查看日志，一边继续操作。命令栏能补全远程路径并调出历史；经常用的命令可以保存成[分组按钮](docs/screenshots/quick-commands-zh-CN.png)。不需要远程主机时，点「+」旁的终端按钮即可打开本地 Shell。

**排查服务器。** 左上角显示 Linux 主机的 CPU、内存、磁盘和网络状态。[系统信息](docs/screenshots/system-info-zh-CN.png)汇总内核、硬件和地址；「进程」和「网络」页可进一步查找占用资源的进程和监听端口。监控依赖远端 `/proc` 和 SSH exec 通道。

**传文件、改配置。** SFTP 面板可跟随终端目录。拖入文件或文件夹即可上传，大量小文件可打包传输；在[传输队列](docs/screenshots/transfers-zh-CN.png)查看进度、取消或重试。双击远程文本文件可直接编辑；保存会保留编码和换行符，若远端文件已被修改，会先提示冲突。

![远程文件编辑器：以标签切换部署脚本和 YAML 配置](docs/screenshots/file-editor-zh-CN.png)

## 按自己的习惯设置

界面支持中英文和明暗主题。终端可调整字体、编码、[配色](docs/screenshots/terminal-colors-zh-CN.png)、[背景图](docs/screenshots/terminal-background-zh-CN.png)和[快捷键](docs/screenshots/shortcuts-zh-CN.png)，文件面板可以更换[图标主题](docs/screenshots/file-icon-themes-zh-CN.png)。多台电脑之间可将连接与设置在本机加密后，同步到自己的 GitHub Gist、WebDAV 或 S3 兼容存储。

## 从源码运行

安装 Go 1.27.3 或更高版本，在仓库根目录运行：

```sh
go tool mygo dev
```

首次启动会下载 libghostty-vt。`go tool mygo build` 将应用打包到 `build/<platform>/`。详见[开发指南](docs/zh-CN/development.md)、[配置文件说明](docs/zh-CN/configuration.md)、[更新日志](CHANGELOG.md)和[贡献指南](CONTRIBUTING.md)。

## 许可

Finallyshell 公开源码，但不是 OSI 定义的开源软件。非商业使用适用 PolyForm Noncommercial 1.0.0；组织内部使用可选择 PolyForm Internal Use 1.0.0。商业分发需另行授权，完整条款见 [LICENSE](LICENSE)。
