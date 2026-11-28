# Finallyshell

**English** · [简体中文](README.zh-CN.md)

Finallyshell is a native SSH client for macOS, Windows and Linux. It keeps FinalShell’s layout: check server health and switch sessions on the left, work in the terminal on the right, and browse remote files below it. It is built in Go with MyGo and uses libghostty-vt for the terminal. No Java runtime is required.

![Server monitor and sessions on the left, with a terminal and remote directory listing on the right](docs/screenshots/main-en.png)

## Install

Download a stable build from the [upstream GitHub Releases page](https://github.com/TooonyChen/finallyshell/releases/latest). This README describes the current source tree; released builds may differ.

| System | Package |
| --- | --- |
| macOS | Choose the `arm64` (Apple silicon) or `amd64` (Intel) `.dmg` and drag the app into Applications. |
| Windows x64 | Use the `.exe` installer or extract the portable `.zip`. |
| Linux x64 / ARM64 | Install the `.deb` on Debian or Ubuntu. On other distributions, extract the `.tar.gz` and run `sh install.sh` to install under `~/.local`. |

On first launch, macOS may require **Open Anyway** in System Settings › Privacy & Security. Windows SmartScreen may warn about the unsigned installer. Verify the download source before proceeding. On Linux, the tray icon needs `libayatana-appindicator3`, and saving passwords across restarts requires a Secret Service keyring. The app can check for updates; for `.deb` installations, install the new package.

## Connect to your first host

1. Open the connection manager (`Cmd+O` on macOS, `Ctrl+Shift+O` on Windows or Linux). Create an SSH host, enter its address, port and username, and choose password, private key or SSH agent authentication.
2. Double-click the host to connect. Verify the host key fingerprint with the server administrator on first use; subsequent connections check the recorded key. Remembered passwords and key passphrases go in the system credential store, not `hosts.json`.
3. Change directories in the terminal; the SFTP panel below can follow along. To work on your own computer instead, click the terminal button beside **+**. No SSH connection is needed.

## Everyday tasks

| Task | What you can do |
| --- | --- |
| Organize hosts | Group hosts in folders, search them, or import from FinalShell, Xshell, SecureCRT, MobaXterm, SSH config, CSV or Excel. Encrypted passwords from other clients are not imported. |
| Connect through a proxy | Configure SOCKS5, HTTP proxies or chained jump hosts. Set up local, remote or dynamic port forwarding and check status and traffic in the Tunnels tab. |
| Work in the terminal | Drag vertical tabs to reorder sessions and split a terminal to run several shells over one SSH connection. The command bar offers remote path completion and history; save frequent commands as grouped buttons. Customize fonts, colors, backgrounds, encodings and shortcuts. |
| Transfer and edit files | Drop files or directories to upload them. Track, cancel or retry transfers in the queue, or stream many small files as an archive. Double-click a remote text file to edit it; the editor warns on save if the remote copy has changed. |
| Inspect a Linux server | Check CPU, memory, disks, network and load; filter processes and inspect listening ports and active connections. Monitoring reads the remote `/proc` filesystem and requires a Linux host that allows SSH exec channels. |
| Work across computers | Encrypt connections and settings locally and sync them through your own GitHub Gist, WebDAV or S3-compatible storage. The interface supports English and Simplified Chinese, with light and dark themes. |

## Optional AI agent

Set an OpenAI-compatible endpoint, model and API key in **Options › AI agent**, then press `Ctrl+Shift+I` to switch the focused pane from Shell to Agent. Ask a question directly in the terminal. When a shell command fails, you can also choose to send recent error output to the configured endpoint for analysis.

You can edit or reject proposed commands. **Nothing proposed runs until you approve it.** Each approved command runs in a separate process, so a `cd` there does not change your interactive shell’s directory. Remote execution requires the SSH host to allow exec channels. The API key stays in the system credential store; questions, replies and execution results remain in terminal scrollback.

![Agent mode showing a user question, the suggested shell script and the controls to run, edit or reject it](docs/screenshots/agent-approval-en.png)

## Run from source

From the repository root, with Go 1.27.3 or later:

```bash
go tool mygo dev
```

The first run downloads libghostty-vt. To package the app, run `go tool mygo build`; the output is in `build/<platform>/`.

## Documentation and license

- [Feature guide](docs/en/features.md): panes, transfers, monitoring and keyboard shortcuts.
- [Configuration](docs/en/configuration.md): where hosts, settings and credentials are stored.
- [Development guide](docs/en/development.md) · [Contributing](CONTRIBUTING.md) · [Changelog](CHANGELOG.md)

Finallyshell is source-available, not OSI open source. Use it under PolyForm Noncommercial 1.0.0 for noncommercial purposes or PolyForm Internal Use 1.0.0 within your organization. Commercial distribution requires a separate license. See [LICENSE](LICENSE) for the full terms.
