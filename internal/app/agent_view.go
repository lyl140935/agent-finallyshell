package app

import (
	"math"
	"strings"

	"finallyshell/internal/icons"
	"finallyshell/locales"

	"github.com/egoist/mygo/plugins/terminal/inline"
	"github.com/egoist/mygo/ui"
)

var agentViolet = ui.Hex("#a398ff")

func (a *App) terminalModeBar(c *ui.Context, s *Session) {
	p := s.pane()
	fg, bg := a.termColors().Foreground, a.termColors().Background
	location := p.term.Title()
	if s.isLocal() {
		location = s.target()
	} else if location == "" {
		location = s.target()
		if dir := s.shellDir(); dir != "" {
			location += ":" + dir
		}
	}
	ui.Row(c.Key("terminal-mode")).FillWidth().AlignItems(ui.Center).Padding(3, 10).Gap(10).
		Background(bg.Mix(fg, 0.04)).BorderWidth(0, 0, 1, 0).BorderColor(fg.Alpha(0.12)).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).MinWidth(0).Shrink(1).Children(func() {
			ui.Icon(c, icons.Get("terminal")).FontSize(12).TextColor(fg.Alpha(0.45)).Shrink(0)
			ui.Text(c, location).FontSize(12).TextColor(fg.Alpha(0.72)).SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
		})
		ui.Row(c).Gap(2).Padding(1).Radius(12).Background(bg.Mix(fg, 0.06)).Border(1, fg.Alpha(0.12)).
			AlignItems(ui.Center).Shrink(0).Children(func() {
			if agentModeButton(c, locales.AgentModeShell(), "square-terminal", !p.assistant.on, ui.Hex("#45b6ff"), fg, bg) {
				a.setAgentMode(s, false)
			}
			if agentModeButton(c, locales.AgentModeAgent(), "sparkles", p.assistant.on, agentViolet, fg, bg) {
				a.setAgentMode(s, true)
			}
		})
		ui.Text(c, locales.AgentSwitchHint()).FontSize(11).TextColor(fg.Alpha(0.48)).SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
		if p.assistant.on && p.assistant.status == nil && len(p.assistant.entries) != 0 {
			ui.Box(c).Grow(1)
			label := locales.AgentNewSession()
			button := ui.ButtonBase(c.Key("agent-new-session")).Label(label).KeepFocus().Cursor(ui.CursorPointer).Shrink(0).
				AlignItems(ui.Center).Gap(4).Padding(2, 8).Radius(6).Border(1, fg.Alpha(0.18)).Background(bg.Mix(fg, 0.07))
			if button.Hovered() {
				button.Background(bg.Mix(fg, 0.14)).Border(1, agentViolet.Alpha(0.6))
			}
			button.Children(func() {
				ui.Icon(c, icons.Get("plus")).FontSize(11).TextColor(agentViolet)
				ui.Text(c, label).FontSize(11).TextColor(fg).SingleLine()
			})
			if button.Clicked() {
				p.newAgentSession()
				s.panes.refocus = true
			}
		}
	})
}

func agentModeButton(c *ui.Context, text, icon string, selected bool, accent, fg, bg ui.Color) bool {
	border, body, ink := ui.Transparent, ui.Transparent, fg.Alpha(0.68)
	if selected {
		border, body, ink = accent.Alpha(0.75), bg.Mix(accent, 0.18), fg
	}
	button := ui.ButtonBase(c.Key(text)).Label(text).KeepFocus().Cursor(ui.CursorPointer).Shrink(0).
		Padding(2, 8).Gap(4).AlignItems(ui.Center).Radius(10).Border(1, border).Background(body)
	if !selected && button.Hovered() {
		button.Background(fg.Alpha(0.08))
		ink = fg.Alpha(0.9)
	}
	button.Children(func() {
		iconColor := accent.Alpha(0.75)
		if selected {
			iconColor = accent
		}
		ui.Icon(c, icons.Get(icon)).FontSize(12).TextColor(iconColor)
		ui.Text(c, text).Font("monospace").FontSize(11).TextColor(ink).SingleLine()
	})
	return button.Clicked()
}

func agentAction(c *ui.Context, text string, fg, bg ui.Color) ui.Element {
	return smallButton(c, text).Radius(4).TextColor(fg).Background(bg)
}

func (a *App) syncAgentTerminal(p *pane, connected bool) {
	if p == nil || p.term == nil {
		return
	}
	st := &p.assistant
	active := connected && st.on
	accept := active && st.status == nil && st.pending() == nil && !p.find.open && len(st.transcriptQueue) == 0
	p.term.SetInlineConfig(terminal.InlineConfig{
		Active:      active,
		AcceptInput: accept,
		Placeholder: locales.AgentPromptPlaceholder(),
		CursorColor: agentViolet,
		OnSubmit: func(text string) {
			a.askAgent(p, text, text)
		},
		OnCancel: func() {
			if st.status != nil && st.statusIsThinking() {
				st.stop()
				a.redraw()
			}
		},
	})
}

// agentInlineSlot embeds the active Agent control block (approval, status, or
// error) into reserved rows of the terminal's scrollback stream so it moves
// strictly with scroll history and never floats over terminal text.
func (a *App) agentInlineSlot(c *ui.Context, s *Session, p *pane) {
	st := &p.assistant
	pending := st.pending()
	hasSlot := pending != nil || st.status != nil || st.needsSettings || st.requestErr != nil
	if !hasSlot || p.find.open || len(st.transcriptQueue) != 0 {
		st.slotRows, st.slotKind = 0, ""
		p.term.SetInlineSlot(0)
		return
	}
	ch := p.term.CellHeight()
	if ch <= 0 {
		ch = max(a.termFont.Size*1.35, 16)
	}
	kind, estH := agentSlotEstimate(st, pending)
	if st.slotKind != kind {
		st.slotKind = kind
		st.slotRows = max(2, int(math.Ceil(float64(estH/ch))))
	}
	rows := max(2, st.slotRows)
	p.term.SetInlineSlot(rows)

	at, visible := p.term.InlineSlotRect()
	if !visible {
		return
	}
	fg, bg := a.termColors().Foreground, a.termColors().Background
	muted := fg.Alpha(0.65)
	slot := ui.Column(c.Key("agent-slot")).Absolute().Left(at.X).Width(at.W).Top(at.Y).
		HandleInput(p.term.ScrollInput)
	slot.Children(func() {
		switch {
		case pending != nil:
			a.agentApproval(c, s, p, pending, fg, bg)
		case st.status != nil:
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Padding(4, 8).
				BorderWidth(0, 0, 0, 2).BorderColor(agentViolet.Alpha(0.7)).Children(func() {
				ui.Spinner(c).FontSize(12).TextColor(agentViolet)
				ui.Text(c, st.status()).FontSize(12).TextColor(muted)
				if st.statusIsThinking() {
					stop := ui.ButtonBase(c).Label(locales.AgentStop()).KeepFocus().Cursor(ui.CursorPointer).Padding(2, 6).Gap(4).AlignItems(ui.Center)
					stop.Children(func() {
						ink := ui.Hex("#ff776f")
						ui.Icon(c, icons.Get("circle-stop")).FontSize(13).TextColor(ink)
						ui.Text(c, locales.AgentStop()).FontSize(12).TextColor(ink)
					})
					if stop.Clicked() {
						st.stop()
						s.panes.refocus = true
					}
				}
			})
		case st.needsSettings:
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Padding(4, 8).
				BorderWidth(0, 0, 0, 2).BorderColor(agentViolet.Alpha(0.7)).Children(func() {
				ui.Text(c, locales.AgentSettingsMissing()).FontSize(12).TextColor(muted).Grow(1).MinWidth(0)
				if agentAction(c, locales.OptionsAgent(), agentViolet, bg.Mix(fg, 0.10)).Clicked() {
					a.openAIAgentSettings()
				}
				if agentAction(c, locales.AgentRetry(), fg, bg.Mix(fg, 0.10)).Clicked() {
					a.requestAgent(p)
				}
			})
		case st.requestErr != nil:
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Padding(4, 8).
				BorderWidth(0, 0, 0, 2).BorderColor(ui.Hex("#ef9978").Alpha(0.8)).Children(func() {
				ui.Text(c, locales.AgentRequestFailed(st.requestErr.Error())).FontSize(12).TextColor(muted).Grow(1).MinWidth(0)
				if agentAction(c, locales.AgentRetry(), fg, bg.Mix(fg, 0.10)).Clicked() {
					a.requestAgent(p)
				}
			})
		}
	})
	if measured := slot.Bounds().H; measured > 0 {
		need := max(2, min(18, int(math.Ceil(float64((measured+2)/ch)))))
		if need != rows {
			st.slotRows = need
			p.term.SetInlineSlot(need)
			c.Invalidate()
		}
	} else {
		c.Invalidate()
	}
}

func agentSlotEstimate(st *agentSession, pending *agentEntry) (kind string, estH float32) {
	switch {
	case pending != nil:
		lines := max(1, min(10, strings.Count(pending.command, "\n")+1))
		height := float32(42 + lines*18 + 12)
		if st.editing {
			height += 16
		}
		if st.commandInvalid {
			height += 22
		}
		return "approval", height
	case st.status != nil:
		return "status", 30
	case st.needsSettings:
		return "settings", 32
	default:
		return "error", 32
	}
}

func (st *agentSession) statusIsThinking() bool {
	return len(st.entries) == 0 || st.entries[len(st.entries)-1].state != agentRunning
}

func (st *agentSession) pending() *agentEntry {
	if n := len(st.entries); st.on && n != 0 && st.entries[n-1].state == agentPending {
		return &st.entries[n-1]
	}
	return nil
}

func (a *App) agentApproval(c *ui.Context, s *Session, p *pane, e *agentEntry, fg, bg ui.Color) {
	st := &p.assistant
	surface := bg.Mix(fg, 0.06)
	ui.Column(c.Key("approval")).FillWidth().Background(surface).
		BorderWidth(0, 0, 0, 2).BorderColor(agentViolet.Alpha(0.85)).Children(func() {
		ui.Row(c).FillWidth().Padding(4, 8).Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Text(c, locales.AgentCommandApproval()).FontSize(12).TextColor(fg).Grow(1).MinWidth(0)
			run := agentAction(c, locales.AgentExecute(), bg, fg).KeepFocus().Tooltip("Ctrl+Enter").Clicked()
			edit := locales.AgentEdit()
			if st.editing {
				edit = locales.AgentEditDone()
			}
			if agentAction(c, edit, fg, surface.Mix(fg, 0.11)).KeepFocus().Clicked() {
				st.editing = !st.editing
				st.slotRows, st.slotKind = 0, ""
				if !st.editing {
					s.panes.refocus = true
				}
			}
			if agentAction(c, locales.AgentReject(), fg, surface.Mix(fg, 0.11)).KeepFocus().Clicked() {
				a.rejectAgent(p, e)
				s.panes.refocus = true
			}
			if run && e.state == agentPending {
				a.runAgentCommand(s, p, e)
				s.panes.refocus = true
			}
		})
		if e.state == agentPending && st.editing {
			ui.TextArea(c, &e.command).Lines(2, 10).FillWidth().Padding(6, 8).
				Font(a.termFont.Family).FontSize(a.termFont.Size).
				Background(bg).TextColor(fg).Label(locales.AgentCommandApproval()).AutoFocus()
		} else {
			ui.Text(c, "$ "+e.command).FillWidth().Padding(4, 8).
				Font(a.termFont.Family).FontSize(a.termFont.Size).TextColor(fg).Selectable()
		}
		if e.state == agentPending && st.commandInvalid {
			ui.Text(c, locales.AgentInvalidCommand()).Padding(2, 8).FontSize(12).TextColor(ui.Hex("#ef9978"))
		}
	})
}

func (a *App) shellFailureRow(c *ui.Context, s *Session, p *pane) {
	fg := a.termColors().Foreground
	ui.Row(c.Key("shell-failure")).AlignItems(ui.Center).Gap(7).Padding(2, 0, 2, 9).
		BorderWidth(0, 0, 0, 2).BorderColor(fg.Alpha(0.2)).Children(func() {
		ui.Icon(c, icons.Get("sparkles")).FontSize(12).TextColor(agentViolet)
		ui.Text(c, locales.AgentShellFailed()).FontSize(12).TextColor(fg).MinWidth(0).Shrink(1)
		switchMode := agentAction(c, locales.AgentSwitch(), agentViolet, ui.Transparent).Clicked()
		dismiss := agentAction(c, locales.AgentDismissFailure(), fg.Alpha(0.65), ui.Transparent).Clicked()
		if switchMode {
			detail := p.failure.message
			if p != s.pane() {
				a.focusPane(s, p, false)
			}
			p.failure.reset()
			a.setAgentMode(s, true)
			a.askAgent(p, locales.AgentShellFailed(), locales.AgentShellFailed()+"\n\n"+detail)
		} else if dismiss {
			p.failure.reset()
			s.panes.refocus = true
			a.redraw()
		}
	})
}
