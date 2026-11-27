package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"finallyshell/internal/monitor"
	"finallyshell/internal/remotefs"
	"finallyshell/locales"

	"github.com/egoist/mygo/ui"
	"golang.org/x/crypto/ssh"
)

var shellFailurePattern = regexp.MustCompile(`(?mi)^(?:command ['’].+['’] not found(?:,.*)?|[^\n]+: (?:command not found|not found|permission denied|no such file or directory)(?:\r?$)|[^\n]+ is not recognized as (?:an internal or external command|the name of a cmdlet)[^\n]*|(?:bash|zsh|sh): [^\n]*syntax error[^\n]*)`)

type shellFailure struct {
	message string
	cancel  context.CancelFunc
	watch   uint64
}

func (f *shellFailure) reset() {
	if f.cancel != nil {
		f.cancel()
		f.cancel = nil
	}
	f.watch++
	f.message = ""
}

func (a *App) watchShellKey(p *pane, mods ui.Modifiers, key ui.Key) {
	if key == ui.KeyEnter && mods == 0 {
		a.watchShellOutput(p)
	}
}

func (a *App) watchShellOutput(p *pane) {
	if p == nil || p.term == nil || p.assistant.on {
		return
	}
	f := &p.failure
	f.reset()
	watch := f.watch
	term := p.term
	before := strings.TrimRight(term.Text(), "\r\n ")
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	f.cancel = cancel
	go func() {
		defer cancel()
		delay := 150 * time.Millisecond
		for {
			select {
			case <-ctx.Done():
				return
			case <-term.Done():
				return
			case <-time.After(delay):
			}
			text := term.Text()
			after, ok := strings.CutPrefix(text, before)
			if !ok || !shellFailurePattern.MatchString(after) {
				delay = min(delay*2, 600*time.Millisecond)
				continue
			}
			detail := agentOutput(after)
			a.post(func() {
				if f.watch == watch && p.term == term && !p.assistant.on {
					f.cancel, f.message = nil, detail
					a.redraw()
				}
			})
			return
		}
	}()
}

func agentOutput(text string) string {
	text = strings.TrimSpace(text)
	if len(text) <= 12000 {
		return text
	}
	text = text[len(text)-12000:]
	for len(text) != 0 && !utf8.RuneStart(text[0]) {
		text = text[1:]
	}
	return text
}

func (a *App) runAgentCommand(s *Session, p *pane, entry *agentEntry) {
	st := &p.assistant
	if p.term == nil || st.status != nil || entry.state != agentPending {
		return
	}
	cmd := strings.ReplaceAll(entry.command, "\r\n", "\n")
	if strings.TrimSpace(cmd) == "" || strings.ContainsFunc(cmd, func(r rune) bool {
		return unicode.IsControl(r) && r != '\n' && r != '\t'
	}) {
		st.commandInvalid = true
		a.redraw()
		return
	}
	st.commandInvalid, st.editing = false, false
	entry.command, entry.state = cmd, agentRunning
	st.request++
	request := st.request
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	st.cancel, st.status = cancel, locales.AgentStatusRunning
	if cmd != entry.proposed {
		p.recordAgentTranscript("$ " + cmd)
	}
	dir, client, local, program := s.shellDir(), s.client, s.isLocal(), p.localProgram
	if !local && !execAllowed(s.Host) {
		entry.state, entry.output = agentUnknown, locales.AgentExecDisabled()
		p.recordAgentTranscript(locales.AgentUnknownResult() + "\n" + entry.output)
		st.stop()
		a.redraw()
		return
	}
	a.redraw()
	go func() {
		defer cancel()
		var output string
		var err error
		if local {
			output, err = runLocalAgentCommand(ctx, program, dir, cmd)
		} else {
			script := cmd + "\n"
			if dir != "" {
				script = "cd " + remotefs.ShellQuote(dir) + " || exit\n" + script
			}
			stdout, stderr, runErr := monitor.RunScript(ctx, client, script)
			output, err = strings.TrimSpace(strings.TrimRight(stdout, "\r\n")+"\n"+stderr), runErr
		}
		var exit int
		var remoteExit *ssh.ExitError
		var localExit *exec.ExitError
		switch {
		case ctx.Err() != nil:
			err = ctx.Err()
		case errors.As(err, &remoteExit):
			exit, err = remoteExit.ExitStatus(), nil
		case errors.As(err, &localExit):
			exit, err = localExit.ExitCode(), nil
		}
		output = agentOutput(strings.ToValidUTF8(output, "�"))
		a.post(func() {
			if st.request != request {
				return
			}
			st.cancel, st.status = nil, nil
			if err != nil {
				entry.state, entry.output = agentUnknown, err.Error()
				if output != "" {
					p.recordAgentTranscript(output)
				}
				p.recordAgentTranscript(locales.AgentUnknownResult() + "\n" + entry.output)
				a.redraw()
				return
			}
			entry.state, entry.output, entry.exit = agentExecuted, output, exit
			text := locales.AgentExited(exit)
			if output != "" {
				text = output + "\n" + text
			}
			p.recordAgentTranscript(text)
			result := fmt.Sprintf("Executed command: %s\nExit code: %d\nOutput:\n%s", cmd, exit, output)
			st.messages = append(st.messages, agentMessage{Role: "user", Content: result})
			a.requestAgent(p)
		})
	}()
}

func runLocalAgentCommand(ctx context.Context, program, dir, command string) (string, error) {
	if program == "" {
		program = os.Getenv("SHELL")
		switch {
		case runtime.GOOS == "windows":
			program = "cmd.exe"
			for _, name := range []string{"pwsh.exe", "powershell.exe"} {
				if path, err := exec.LookPath(name); err == nil {
					program = path
					break
				}
			}
		case program == "" && runtime.GOOS == "darwin":
			program = "/bin/zsh"
		case program == "":
			program = "/bin/sh"
		}
	}
	var args []string
	switch strings.TrimSuffix(strings.ToLower(filepath.Base(program)), ".exe") {
	case "powershell", "pwsh":
		args = []string{"-NoLogo", "-NonInteractive", "-Command", command}
	case "cmd":
		args = []string{"/d", "/c", command}
	default:
		args = []string{"-c", command}
	}
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.WaitDelay = time.Second
	if dir == "" {
		dir, _ = os.UserHomeDir()
	}
	cmd.Dir = dir
	var output agentCommandOutput
	cmd.Stdout, cmd.Stderr = &output, &output
	err := cmd.Run()
	return output.String(), err
}

// agentCommandOutput bounds how much a command can keep in memory.
type agentCommandOutput struct{ bytes.Buffer }

func (out *agentCommandOutput) Write(data []byte) (int, error) {
	if n := min(len(data), 12000-out.Len()); n > 0 {
		out.Buffer.Write(data[:n])
	}
	return len(data), nil
}
