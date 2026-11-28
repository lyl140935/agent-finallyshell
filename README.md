# Finallyshell

**English** · [简体中文](README.zh-CN.md) · [Download](https://github.com/TooonyChen/finallyshell/releases/latest) · [Feature guide](docs/en/features.md)

Finallyshell is a desktop SSH client with an **AI agent built into the terminal**. When you’re not sure which command to run, press `Ctrl+Shift+I` in the current pane and describe what you want to check. The agent can explain a problem or suggest a script. **A proposed command runs only after you review and approve it.**

![A service-status question and the agent’s proposed script, with controls to run, edit or reject it](docs/screenshots/agent-approval-en.png)

## Use the agent in a terminal

To get started, open **Options › AI agent** and enter your OpenAI-compatible endpoint, model and API key. The key stays in the system credential store. SSH works without configuring the agent.

![AI agent settings for your choice of endpoint, model and API key](docs/screenshots/agent-settings-en.png)

| Situation | What to do |
| --- | --- |
| You know what to check but not the command | Switch to Agent and ask, “How can I check nginx errors from the last ten minutes?” If the reply includes a command, check the service name and time range. Edit it before running, or reject it. |
| A shell command just failed | When the shell offers error analysis, choose whether to send recent error output to the configured model endpoint. No need to copy the whole terminal. |
| You need to follow up on a result | After a command finishes, the agent sends the command it ran, its exit code and its output to the same endpoint for analysis. Any next command it proposes needs fresh approval. |

Press `Ctrl+Shift+I` to return to your shell. Questions, replies and results stay in the same terminal scrollback. Starting a new agent conversation resets the model context without clearing that history. Remote execution requires SSH exec channels and runs in a separate process, so a `cd` in a proposed script won’t change your interactive shell’s directory.

## Install

Choose a package from the [upstream releases page](https://github.com/TooonyChen/finallyshell/releases/latest). The screenshots and instructions below follow the current source; a stable release may look or behave differently.

| Platform | Package and installation |
| --- | --- |
| macOS | Choose the `arm64.dmg` for Apple silicon or `amd64.dmg` for Intel. Drag the app to Applications. |
| Windows x64 | Run the `.exe` installer or extract the portable `.zip`. |
| Linux x64 / ARM64 | Install the `.deb` on Debian or Ubuntu. Elsewhere, extract the `.tar.gz` and run `sh install.sh` to install under `~/.local`. |

macOS or Windows may warn on first launch about notarization or signing. Check the download source before proceeding. On Linux, the tray icon needs `libayatana-appindicator3`, and remembering passwords across restarts requires a Secret Service keyring. To update a `.deb` installation, install the newer package.

## Connect to your first server

Open the connection manager (`Cmd+O` on macOS, `Ctrl+Shift+O` on Windows or Linux). Create a host, enter its address, port and username, and choose password, private key or SSH agent authentication. Double-click the host to connect. Verify its host key fingerprint on first use. Remembered passwords and key passphrases go in the system credential store rather than the host configuration file.

![Connection manager with hosts organized into folders](docs/screenshots/connection-manager-en.png)

- **Already have a host list?** [Import connections](docs/screenshots/import-finalshell-en.png) from FinalShell, Xshell, SecureCRT, MobaXterm, `~/.ssh/config`, CSV or Excel. Encrypted passwords from other clients are not imported. Return to a host from [Quick Connect](docs/screenshots/quick-connect-en.png) or the sidebar’s [connection tree](docs/screenshots/connections-en.png).
- **Server on a private network?** Set a [SOCKS5 proxy, HTTP proxy or jump host](docs/screenshots/connection-proxy-en.png). Configure [local, remote or dynamic forwarding](docs/screenshots/connection-tunnels-en.png) and check its status in the Tunnels tab once connected.

## Work within a session

![Main window with the active host’s monitor and session list beside its terminal and remote files](docs/screenshots/main-en.png)

**Run commands.** Split a terminal to watch logs in one pane while working in another, over the same SSH connection. The command bar completes remote paths and recalls history. Save repeated commands as [grouped buttons](docs/screenshots/quick-commands-en.png). For a local shell instead, click the terminal button beside **+**.

**Inspect the server.** The upper-left panel shows CPU, memory, disk and network activity on Linux hosts. [System info](docs/screenshots/system-info-en.png) lists the kernel, hardware and addresses. Use the Processes and Network tabs to find resource-heavy processes and listening ports. Monitoring needs the remote `/proc` filesystem and an SSH exec channel.

**Transfer files and edit configuration.** The SFTP panel can follow the shell’s directory. Drop files or folders to upload them; send many small files together as an archive. Use the [transfer queue](docs/screenshots/transfers-en.png) to check progress, cancel or retry. Double-click a remote text file to edit it. Saving preserves its encoding and line endings and warns if the remote copy has changed.

![Remote editor with tabs for a deployment script and a YAML configuration file](docs/screenshots/file-editor-en.png)

## Make it your workspace

Choose English or Simplified Chinese and a light or dark appearance. Adjust the terminal font, encoding, [colors](docs/screenshots/terminal-colors-en.png), [background image](docs/screenshots/terminal-background-en.png) and [shortcuts](docs/screenshots/shortcuts-en.png), or switch the file panel’s [icon theme](docs/screenshots/file-icon-themes-en.png). To share connections and settings across computers, encrypt them locally and sync through your own GitHub Gist, WebDAV folder or S3-compatible storage.

## Run from source

Install Go 1.27.3 or later and run this from the repository root:

```sh
go tool mygo dev
```

The first run downloads libghostty-vt. To package the app in `build/<platform>/`, run `go tool mygo build`. See the [development guide](docs/en/development.md), [configuration reference](docs/en/configuration.md), [changelog](CHANGELOG.md) and [contributing guide](CONTRIBUTING.md).

## License

Finallyshell is source-available, not OSI open source. Noncommercial use is covered by PolyForm Noncommercial 1.0.0; organizations can choose PolyForm Internal Use 1.0.0 for internal use. Commercial distribution requires a separate license. See [LICENSE](LICENSE) for the full terms.
