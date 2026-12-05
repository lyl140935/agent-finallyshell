package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"finallyshell/internal/config"
	"finallyshell/internal/sshtest"
	"finallyshell/locales"

	"github.com/egoist/mygo/plugins/terminal/inline"
	"github.com/egoist/mygo/ui"
)

func TestTerminalAgentWorkflow(t *testing.T) {
	a, p := testApp(t)
	s := demoSession(a, "web-1", "192.0.2.7")
	a.active = 0
	executed := make(chan [2]string, 2)
	sshServer := sshtest.Start(t)
	sshServer.HandleExec(func(command, stdin string) (string, string, uint32) {
		select {
		case executed <- [2]string{command, stdin}:
		default:
			t.Error("unexpected extra SSH command")
		}
		return "ready\n", "warning\n", 7
	})
	s.client = sshServer.Dial(t)
	conn := &keyConn{done: make(chan struct{})}
	defer close(conn.done)
	opts := a.terminalOptions(s.Host)
	opts.Conn = conn
	opts.OnKey = func(mods ui.Modifiers, key ui.Key) bool {
		a.watchShellKey(s.pane(), mods, key)
		return false
	}
	var err error
	term, err := terminal.New(opts)
	if err != nil {
		t.Fatal(err)
	}
	s.setTerm(term)
	defer s.disconnect()
	term.Feed([]byte("\x1b]0;ubuntu@web-1:/home/ubuntu\a\x1b]7;file://web-1/home/ubuntu\a\x1b[32mubuntu@web-1:~$\x1b[0m ls\r\nlogs  app\r\n\x1b[32mubuntu@web-1:~$\x1b[0m "))

	requests := make(chan string, 4)
	responses := make(chan string, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req agentChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) == 0 {
			t.Errorf("invalid request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		requests <- req.Messages[len(req.Messages)-1].Content
		select {
		case answer := <-responses:
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": agentMessage{Role: "assistant", Content: answer}}}})
		case <-r.Context().Done():
		}
	}))
	defer func() {
		s.pane().assistant.stop()
		server.Close()
	}()
	a.settings.AgentEndpoint, a.settings.AgentModel = server.URL, "test-model"
	a.agentKey, a.agentKeyReady = "test-key", true
	p.SetLocale("zh-Hans")
	tt := ui.NewTester(func(c *ui.Context) {
		useTheme(c)
		a.shortcuts(c)
		a.terminalArea(c)
	}, 1240, 560)
	tt.SetLocale("zh-Hans")
	tt.SetDark(true)
	p.tt = tt
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("%v, texts %q", err, tt.Texts())
		}
		tt.Frame()
	}
	awaitRequest := func(part string) {
		t.Helper()
		p.until(t, "model request", func() bool {
			select {
			case text := <-requests:
				if !strings.Contains(text, part) {
					t.Fatalf("request %q is missing %q", text, part)
				}
				return true
			default:
				return false
			}
		})
	}
	auto := &s.pane().assistant
	tt.Frame()
	if bar, ok := tt.Find(locales.AgentModeShell()); !ok || bar.Y > 10 {
		t.Fatalf("Shell control at %+v, present %v", bar, ok)
	}
	saveShot(t, tt, "terminal-shell-zh.png")

	tt.Key(ui.Ctrl|ui.Shift, ui.KeyI)
	tt.Frame()
	view, native := tt.Find("Terminal")
	if !native || view.H < 300 || !tt.Focused("Terminal") {
		t.Fatalf("Agent mode must keep focus on the single live terminal: native=%v view=%+v focused=%v", native, view, tt.Focused("Terminal"))
	}
	if _, overlay := tt.Find(locales.AgentPrompt()); overlay {
		t.Fatal("Agent mode must not overlay a separate TextInput over the terminal")
	}
	// Inline editing happens directly in the live terminal grid without leaking to the shell.
	tt.Type("查看服务状x")
	tt.Key(0, ui.KeyBackspace)
	tt.Type("态")
	if got := term.InlineDraft(); got != "查看服务状态" {
		t.Fatalf("inline draft = %q, want %q", got, "查看服务状态")
	}
	if !strings.Contains(term.Text(), "查看服务状态") {
		t.Fatalf("inline draft is not rendered in the terminal grid: %q", term.Text())
	}
	// Switching to Shell temporarily hides the uncommitted draft; switching back restores it.
	click(locales.AgentModeShell())
	if strings.Contains(term.Text(), "查看服务状态") {
		t.Fatalf("uncommitted Agent draft remained in Shell mode: %q", term.Text())
	}
	click(locales.AgentModeAgent())
	if !strings.Contains(term.Text(), "查看服务状态") || !tt.Focused("Terminal") {
		t.Fatalf("uncommitted Agent draft was not restored in Agent mode: %q", term.Text())
	}
	tt.Key(0, ui.KeyEnter)
	awaitRequest("查看服务状态")
	tt.Frame()
	if !tt.HasText(locales.AgentThinking()) || conn.sent(t, term) != "" {
		t.Fatal("Agent input did not stay in the Agent conversation")
	}
	saveShot(t, tt, "terminal-agent-thinking-zh.png")
	click(locales.AgentModeShell())
	term.Feed([]byte("\r\nbackground job done\r\n\x1b[32mubuntu@web-1:~$\x1b[0m "))
	responses <- "先检查服务状态。\n<command>\r\nfor status in healthy; do\r\n\tprintf '%s' \"$status\"\r\ndone\r\n</command>"
	p.until(t, "the reply while typing in Shell", func() bool { return len(auto.entries) == 2 && auto.status == nil })
	if auto.on || !strings.Contains(term.Text(), "先检查服务状态。") || !tt.Focused("Terminal") {
		t.Fatal("the background reply did not stay in the live terminal with Shell focus")
	}
	click(locales.AgentModeAgent())
	tt.Frame()
	tt.Frame()
	if !tt.HasText(locales.AgentCommandApproval()) || !strings.Contains(term.Text(), "for status in healthy; do") {
		t.Fatalf("approval is missing: %q", tt.Texts())
	}
	approval, _ := tt.Find(locales.AgentCommandApproval())
	command, okCommand := tt.Find("$ for status in healthy; do\n\tprintf '%s' \"$status\"\ndone")
	if !okCommand || command.Y <= approval.Y || command.Y+command.H > approval.Y+100 {
		t.Fatalf("proposed command should be visible directly inside the approval card: command=%+v approval=%+v texts=%q", command, approval, tt.Texts())
	}
	newSession, ok := tt.Find(locales.AgentNewSession())
	if !ok || newSession.Y > 10 || newSession.X < 1050 {
		t.Fatalf("new session action should sit in the terminal header bar, got %+v (approval at %+v)", newSession, approval)
	}
	select {
	case request := <-executed:
		t.Fatalf("command ran before approval: %q", request)
	default:
	}
	saveShot(t, tt, "terminal-agent-approval-zh.png")
	p.SetLocale("")
	tt.Frame()
	saveShot(t, tt, "terminal-agent-approval-en.png")
	p.SetLocale("zh-Hans")
	tt.Frame()

	click(locales.AgentEdit())
	tt.Frame()
	saveShot(t, tt, "terminal-agent-approval-edit-zh.png")
	tt.Key(ui.Ctrl, ui.KeyA)
	const script = "for status in ready; do\n\tprintf '%s' \"$status\"\ndone"
	tt.Type(script)
	if got := auto.pending().command; got != script {
		t.Fatalf("edited script is %q", got)
	}
	click(locales.AgentEditDone())
	tt.Frame()
	if !tt.HasText("$ " + script) {
		t.Fatal("review must show the edited command before approval")
	}
	click(locales.AgentExecute())
	awaitRequest("Executed command: " + script + "\nExit code: 7\nOutput:\nready\nwarning")
	if got := <-executed; got != [2]string{"sh -s", "cd '/home/ubuntu' || exit\n" + script + "\n"} {
		t.Fatalf("SSH execution request = %q", got)
	}
	if got := conn.sent(t, term); got != "" {
		t.Fatalf("interactive shell received %q", got)
	}
	responses <- "服务已就绪。"
	p.until(t, "follow-up answer", func() bool { return len(auto.entries) == 3 && auto.status == nil })
	tt.Frame()
	history := term.Text()
	for _, text := range []string{"logs  app", "查看服务状态", "先检查服务状态。", "for status in ready; do", locales.AgentExited(7), "ready\nwarning", "服务已就绪。"} {
		if !strings.Contains(history, text) {
			t.Fatalf("shared terminal history is missing %q: %q", text, history)
		}
	}
	saveShot(t, tt, "terminal-agent-result-zh.png")

	click(locales.AgentModeShell())
	if term.Text() != history {
		t.Fatal("switching to Shell changed the shared transcript")
	}
	saveShot(t, tt, "terminal-shell-after-agent-zh.png")
	tt.Type("rt")
	term.Feed([]byte("rt"))
	tt.Key(0, ui.KeyEnter)
	term.Feed([]byte("\r\nCommand 'rt' not found, but can be installed with:\r\nsudo apt install rt4-clients\r\nubuntu@web-1:~$ "))
	p.until(t, "Shell failure action", func() bool { return s.pane().failure.message != "" })
	tt.Frame()
	if !tt.HasText(locales.AgentDismissFailure()) || !tt.HasText(locales.AgentSwitch()) {
		t.Fatalf("failure actions are missing: %q", tt.Texts())
	}
	saveShot(t, tt, "terminal-shell-error-zh.png")
	click(locales.AgentSwitch())
	awaitRequest("Command 'rt' not found")
	click(locales.AgentStop())
	if !auto.on || auto.status != nil {
		t.Fatal("Stop did not cancel the request in Agent mode")
	}
	before := term.Text()
	click(locales.AgentNewSession())
	if len(auto.entries) != 0 || len(auto.messages) != 0 || !auto.on || term.Text() != before {
		t.Fatal("new session did not reset just the Agent conversation")
	}
	if got := conn.sent(t, term); got != "rt\r" {
		t.Fatalf("interactive shell received %q for the failed command", got)
	}

	// Long history: cursor is at the bottom row of the live terminal.
	term.Feed([]byte("\r\nfirst shell history row\r\n" + strings.Repeat("login output\r\n", 64) + "\x1b[32mubuntu@web-1:~$\x1b[0m "))
	click(locales.AgentModeShell())
	click(locales.AgentModeAgent())
	tt.Frame()
	cell, shown := term.CursorCell()
	grid, native := tt.Find("Terminal")
	if !native || !shown || !tt.Focused("Terminal") {
		t.Fatalf("Agent cursor %+v (shown=%v) in grid %+v (native=%v, focused=%v)", cell, shown, grid, native, tt.Focused("Terminal"))
	}
	saveShot(t, tt, "terminal-agent-long-history-zh.png")

	// Scrolling up moves the live cursor offscreen; switching modes preserves scroll position.
	tt.Scroll(grid.X+100, grid.Y+100, 0, -1200)
	tt.Frame()
	if _, visible := term.CursorCell(); visible {
		t.Fatal("live cursor stayed visible after scrolling up into history")
	}
	click(locales.AgentModeShell())
	click(locales.AgentModeAgent())
	if _, visible := term.CursorCell(); visible {
		t.Fatal("switching modes jumped to the end of scrollback")
	}

	// Typing in Agent mode while scrolled up scrolls back to the bottom and types at the cursor,
	// just like a native terminal in Shell mode.
	tt.Type("检查磁盘空间")
	tt.Frame()
	if _, visible := term.CursorCell(); !visible || term.InlineDraft() != "检查磁盘空间" {
		t.Fatalf("typing while scrolled up did not snap back to live prompt: visible=%v draft=%q", visible, term.InlineDraft())
	}
	tt.Key(0, ui.KeyEnter)
	awaitRequest("检查磁盘空间")
	responses <- "查看磁盘占用。\n<command>df -h</command>"
	p.until(t, "long history approval reply", func() bool { return auto.pending() != nil && auto.status == nil })
	tt.Frame()
	tt.Frame()
	slotBottom, visBottom := term.InlineSlotRect()
	approvalBottom, okApproval := tt.Find(locales.AgentCommandApproval())
	if !visBottom || !okApproval {
		t.Fatalf("approval slot not visible in long history: vis=%v ok=%v", visBottom, okApproval)
	}
	if approvalBottom.Y < grid.Y+slotBottom.Y-2 || approvalBottom.Y > grid.Y+slotBottom.Y+slotBottom.H {
		t.Fatalf("approval %+v is not aligned to reserved slot %+v in grid %+v", approvalBottom, slotBottom, grid)
	}
	if _, ok := tt.Find("$ df -h"); !ok {
		t.Fatal("the proposed command is missing from the inline approval card")
	}
	saveShot(t, tt, "terminal-agent-long-approval-zh.png")

	// Scrolling up by a small amount moves the approval slot DOWN in lockstep with
	// scrollback rows (partial clip at bottom), never clamping or staying pinned.
	tt.Scroll(approvalBottom.X+20, approvalBottom.Y+6, 0, -40)
	tt.Frame()
	slotShifted, visShifted := term.InlineSlotRect()
	if visShifted && slotShifted.Y <= slotBottom.Y {
		t.Fatalf("approval slot did not move down with scrollback: before=%+v after=%+v", slotBottom, slotShifted)
	}
	saveShot(t, tt, "terminal-agent-approval-scrolled-partial-zh.png")

	// Scrolling further up scrolls the approval slot completely out of view; Ctrl+Enter is ignored.
	tt.Scroll(grid.X+100, grid.Y+100, 0, -1200)
	tt.Frame()
	if _, visGone := term.InlineSlotRect(); visGone || tt.HasText(locales.AgentCommandApproval()) {
		t.Fatalf("approval slot stayed visible after scrolling far into history: vis=%v", visGone)
	}
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Frame()
	select {
	case req := <-executed:
		t.Fatalf("offscreen approval executed via Ctrl+Enter: %q", req)
	default:
	}
	saveShot(t, tt, "terminal-agent-approval-scrolled-away-zh.png")

	// Scrolling back down brings the approval slot back cleanly in view.
	tt.Scroll(grid.X+100, grid.Y+100, 0, 2000)
	tt.Frame()
	if _, visBack := term.InlineSlotRect(); !visBack || !tt.HasText(locales.AgentCommandApproval()) {
		t.Fatalf("approval slot did not return when scrolling back to bottom: vis=%v", visBack)
	}

	click(locales.AgentModeShell())
	tt.Type("echo continued")
	if got := conn.sent(t, term); got != "echo continued" {
		t.Fatalf("interactive shell received %q after switching back", got)
	}
}

func TestTerminalAgentInlineEdgeCases(t *testing.T) {
	a, p := testApp(t)
	s := demoSession(a, "web-2", "192.0.2.8")
	a.active = 0
	conn := &keyConn{done: make(chan struct{})}
	defer close(conn.done)
	opts := a.terminalOptions(s.Host)
	opts.Conn = conn
	term, err := terminal.New(opts)
	if err != nil {
		t.Fatal(err)
	}
	s.setTerm(term)
	defer s.disconnect()
	term.Feed([]byte("\x1b[32mubuntu@web-2:~$\x1b[0m "))

	requests := make(chan string, 4)
	responses := make(chan string, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req agentChatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) == 0 {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		requests <- req.Messages[len(req.Messages)-1].Content
		select {
		case answer := <-responses:
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"message": agentMessage{Role: "assistant", Content: answer}}}})
		case <-r.Context().Done():
		}
	}))
	defer func() {
		s.pane().assistant.stop()
		server.Close()
	}()
	a.settings.AgentEndpoint, a.settings.AgentModel = server.URL, "test-model"
	a.agentKey, a.agentKeyReady = "test-key", true
	tt := ui.NewTester(func(c *ui.Context) {
		useTheme(c)
		a.shortcuts(c)
		a.terminalArea(c)
	}, 900, 420)
	tt.SetLocale("zh-Hans")
	tt.SetDark(true)
	p.tt = tt
	tt.Frame()

	// Switch to Agent mode and exercise cursor movement + line editing in the live grid.
	tt.Key(ui.Ctrl|ui.Shift, ui.KeyI)
	tt.Frame()
	tt.Type("hello world")
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	tt.Type("my ")
	if got := term.InlineDraft(); got != "hello my world" {
		t.Fatalf("draft after left+insert = %q", got)
	}
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Key(0, ui.KeyDelete)
	tt.Type("H")
	tt.Key(ui.Ctrl, ui.KeyE)
	tt.Type("!")
	if got := term.InlineDraft(); got != "Hello my world!" {
		t.Fatalf("draft after Ctrl+A/Delete/Ctrl+E = %q", got)
	}
	tt.Key(ui.Ctrl, ui.KeyW)
	if got := term.InlineDraft(); got != "Hello my " {
		t.Fatalf("draft after Ctrl+W = %q", got)
	}
	tt.Key(0, ui.KeyEscape)
	if got := term.InlineDraft(); got != "" {
		t.Fatalf("Esc did not clear draft: %q", got)
	}

	// Long wrapping draft across multiple terminal rows, then submit.
	longQ := strings.Repeat("check-logs-", 12) + "end"
	tt.Type(longQ)
	tt.Frame()
	if got := term.InlineDraft(); got != longQ {
		t.Fatalf("wrapped draft = %q", got)
	}
	tt.Key(0, ui.KeyEnter)
	p.until(t, "long question request", func() bool {
		select {
		case got := <-requests:
			return got == longQ
		default:
			return false
		}
	})
	responses <- "建议重启服务。\n<command>systemctl restart app</command>"
	p.until(t, "approval pending", func() bool { return s.pane().assistant.pending() != nil })
	tt.Frame()
	tt.Frame()

	// Background shell output arriving while an approval slot is open lands cleanly
	// below the slot without erasing the slot or the proposed command.
	slotBefore, visBefore := term.InlineSlotRect()
	term.Feed([]byte("\r\nasync shell notice\r\n\x1b[32mubuntu@web-2:~$\x1b[0m "))
	tt.Frame()
	slotAfter, visAfter := term.InlineSlotRect()
	if !visBefore || !visAfter || slotAfter.Y != slotBefore.Y {
		t.Fatalf("approval slot should stay anchored in history when shell output appends below: before=%+v(%v) after=%+v(%v)", slotBefore, visBefore, slotAfter, visAfter)
	}
	if !strings.Contains(term.Text(), "async shell notice") || !strings.Contains(term.Text(), "systemctl restart app") {
		t.Fatalf("shared history lost text around inline slot: %q", term.Text())
	}

	// Rejecting records the rejection in terminal history and requests an alternative.
	if err := tt.Click(locales.AgentReject()); err != nil {
		t.Fatal(err)
	}
	p.until(t, "rejection follow-up request", func() bool {
		select {
		case got := <-requests:
			return strings.Contains(got, locales.AgentRejectedContext())
		default:
			return false
		}
	})
	responses <- "可以先查看状态。"
	p.until(t, "rejection answer", func() bool { return s.pane().assistant.status == nil })
	tt.Frame()
	if !strings.Contains(term.Text(), locales.AgentRejected()) || !strings.Contains(term.Text(), "可以先查看状态。") {
		t.Fatalf("rejection transcript missing from terminal: %q", term.Text())
	}

	// Alternate screen defers transcript insertion until leaving alt screen.
	term.Feed([]byte("\x1b[?1049hfullscreen tui"))
	s.pane().recordAgentTranscript("deferred agent note")
	if len(s.pane().assistant.transcriptQueue) != 1 {
		t.Fatalf("expected queued transcript on alt screen, got %q", s.pane().assistant.transcriptQueue)
	}
	term.Feed([]byte("\x1b[?1049l"))
	tt.Frame()
	if len(s.pane().assistant.transcriptQueue) != 0 || !strings.Contains(term.Text(), "deferred agent note") {
		t.Fatalf("queued transcript did not flush after leaving alt screen: queue=%q text=%q", s.pane().assistant.transcriptQueue, term.Text())
	}
	if got := conn.sent(t, term); got != "" {
		t.Fatalf("Agent inline editing leaked %q to the shell PTY", got)
	}
}

func TestAIAgentSettingsPersist(t *testing.T) {
	a, p := testApp(t)
	a.openOptions()
	tt := p.show(t, WindowOptions)
	if err := tt.Click(locales.OptionsAgent()); err != nil {
		t.Fatal(err)
	}
	p.until(t, "the API key loaded", func() bool { return a.agentKeyReady })
	const endpoint = "https://example.test/v1"
	const model = "test-model"
	const key = "test-key-for-credential-store"
	typeInto(t, tt, locales.AgentEndpoint(), endpoint)
	typeInto(t, tt, locales.AgentModel(), model)
	typeInto(t, tt, locales.AgentAPIKey(), key)
	p.until(t, "the API key saved", func() bool { return p.secrets()[agentAPIKeyName] == key })
	settings, err := os.ReadFile(filepath.Join(config.Dir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(settings), key) {
		t.Fatal("the API key was written to settings.json")
	}
	saveShot(t, tt, "options-ai-agent-en.png")
	p.SetLocale("zh-Hans")
	tt.Frame()
	saveShot(t, tt, "options-ai-agent-zh.png")

	p2 := newFakePlatform(t)
	p2.fakeSecrets = p.fakeSecrets
	b := New(p2)
	b.openAIAgentSettings()
	p2.show(t, WindowOptions)
	p2.until(t, "the saved API key loaded", func() bool { return b.agentKeyReady })
	if b.settings.AgentEndpoint != endpoint || b.settings.AgentModel != model || b.agentKey != key {
		t.Fatal("the saved Agent configuration was not restored")
	}
	a.closeWindow(WindowOptions)
	b.closeWindow(WindowOptions)
}

func TestAIAgentAutoFetchAndSelectModel(t *testing.T) {
	var fetchCount atomic.Int32
	var failMode atomic.Bool
	var modelsVersion atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		fetchCount.Add(1)
		if failMode.Load() {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"message":"bad key"}}`))
			return
		}
		if r.Header.Get("Authorization") != "Bearer sk-live" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"message":"unauthorized"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if modelsVersion.Load() == 0 {
			_, _ = w.Write([]byte(`{"data":[{"id":"gpt-6.2-sol"},{"id":"deepseek-chat"},{"id":"claude-sonnet-4"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"gpt-6.2-sol"},{"id":"o4-mini"}]}`))
	}))
	defer server.Close()

	a, p := testApp(t)
	a.agentModels.debounce = 20 * time.Millisecond
	a.settings.AgentEndpoint = server.URL + "/v1"
	a.settings.AgentModel = "gpt-6.2-sol"
	p.fakeSecrets.put(agentAPIKeyName, "sk-live")
	p.SetLocale("zh-Hans")

	a.openAIAgentSettings()
	defer a.closeWindow(WindowOptions)
	tt := p.show(t, WindowOptions)
	tt.SetLocale("zh-Hans")
	tt.SetDark(true)
	p.tt = tt

	// Opening Options › AI Agent automatically fetches models once the saved key loads.
	p.until(t, "auto-fetched models", func() bool {
		return a.agentModels.done && len(a.agentModels.models) == 3
	})
	wantModels := []string{"claude-sonnet-4", "deepseek-chat", "gpt-6.2-sol"}
	if !slices.Equal(a.agentModels.models, wantModels) {
		t.Fatalf("models = %v, want %v", a.agentModels.models, wantModels)
	}
	if !tt.HasText(locales.AgentModelsLoaded(3)) {
		t.Fatalf("loaded status missing from %q", tt.Texts())
	}

	// Clicking the Model combobox opens the dropdown with all fetched models.
	f, ok := tt.AccessByRole(ui.RoleComboBox, locales.AgentModel())
	if !ok {
		t.Fatalf("model combobox not found")
	}
	tt.ClickAt(f.Bounds.X+f.Bounds.W/2, f.Bounds.Y+f.Bounds.H/2)
	tt.Frame()
	if !tt.HasText("claude-sonnet-4") || !tt.HasText("deepseek-chat") {
		t.Fatalf("model dropdown did not show fetched models: %q", tt.Texts())
	}
	saveShot(t, tt, "options-ai-agent-models-open-zh.png")

	// Choosing a model from the dropdown updates and persists the setting.
	if err := tt.Click("deepseek-chat"); err != nil {
		t.Fatalf("click model option: %v", err)
	}
	tt.Frame()
	if a.settings.AgentModel != "deepseek-chat" {
		t.Fatalf("AgentModel = %q, want deepseek-chat", a.settings.AgentModel)
	}
	if got := fieldValue(t, tt, locales.AgentModel()); got != "deepseek-chat" {
		t.Fatalf("model input = %q, want deepseek-chat", got)
	}

	// Typing filters the dropdown and custom model IDs remain supported.
	typeInto(t, tt, locales.AgentModel(), "custom-model-x")
	tt.Frame()
	if a.settings.AgentModel != "custom-model-x" {
		t.Fatalf("custom AgentModel = %q, want custom-model-x", a.settings.AgentModel)
	}

	// Clicking Refresh immediately refetches models from the endpoint.
	modelsVersion.Store(1)
	before := fetchCount.Load()
	if err := tt.Click(locales.AgentRefreshModels()); err != nil {
		t.Fatalf("click refresh models: %v", err)
	}
	p.until(t, "refreshed models", func() bool {
		return fetchCount.Load() > before && a.agentModels.done && slices.Equal(a.agentModels.models, []string{"gpt-6.2-sol", "o4-mini"})
	})
	if a.settings.AgentModel != "custom-model-x" {
		t.Fatalf("refresh overwrote chosen model: %q", a.settings.AgentModel)
	}

	// Editing the API key triggers a debounced re-fetch, and failures are displayed clearly.
	failMode.Store(true)
	before = fetchCount.Load()
	typeInto(t, tt, locales.AgentAPIKey(), "sk-bad")
	p.until(t, "debounced error fetch", func() bool {
		return fetchCount.Load() > before && a.agentModels.done && a.agentModels.err != nil
	})
	if !tt.HasText(locales.AgentModelsFailed("bad key")) {
		t.Fatalf("error message missing from %q", tt.Texts())
	}
}
