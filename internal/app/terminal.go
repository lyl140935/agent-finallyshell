package app

import (
	"finallyshell/internal/icons"
	"finallyshell/locales"

	"github.com/egoist/mygo/ui"
)

// terminalArea shows the active session's terminal, its panes, or what
// keeps it from showing.
func (a *App) terminalArea(c *ui.Context) {
	s := a.current()
	if s == nil || s.isNewTab() {
		a.startPage(c, s)
		return
	}
	colors := a.termColors()
	termText := colors.Foreground
	area := ui.Column(c.Key(s.ID)).Fill().Background(colors.Background)
	a.reconnectShortcut(area, s)
	area.Children(func() {
		if s.status != statusConnected {
			a.statusBanner(c, s)
		}
		if s.term() != nil {
			if s.status == statusConnected {
				a.terminalModeBar(c, s)
			}
			a.paneArea(c, s)
			if !s.pane().assistant.on && a.commandBarOn() {
				a.commandBar(c, s)
			}
			return
		}
		connecting := s.status == statusConnecting
		msg := ui.Column(c.Key(connecting)).Grow(1).Center().Gap(12)
		if !connecting {
			// For the key that connects again.
			msg.Focusable().FocusRing(false).AutoFocus()
		}
		msg.Children(func() {
			if s.status == statusConnecting {
				ui.Spinner(c).TextColor(termText).FontSize(22)
				ui.Text(c, locales.ConnectingTo(s.target())).TextColor(termText)
			} else {
				ui.Text(c, s.statusText()).TextColor(termText).FontSize(15)
			}
		})
		if a.commandBarOn() {
			a.commandBar(c, s) // disabled, until the shell is there
		}
	})
}

// statusBanner is the bar over the terminal of a session that is not
// connected, with what went wrong and a button to connect again.
func (a *App) statusBanner(c *ui.Context, s *Session) {
	if s.status == statusConnecting && s.term() == nil {
		return
	}
	bg := ui.Hex("#7f1d1d")
	border := ui.Hex("#991b1b")
	icon := "unplug"
	if s.status == statusConnecting {
		bg = ui.Hex("#78350f")
		border = ui.Hex("#92400e")
		icon = "refresh-cw"
	}
	ui.Row(c).Background(bg).BorderWidth(0, 0, 1, 0).BorderColor(border).
		Padding(7, 12).Gap(10).AlignItems(ui.Center).Children(func() {
		if s.status == statusConnecting {
			ui.Spinner(c).FontSize(13).TextColor(ui.Hex("#fef3c7"))
		} else {
			ui.Icon(c, icons.Get(icon)).FontSize(14).TextColor(ui.Hex("#fecaca")).Shrink(0)
		}
		msg := s.statusText()
		if s.err != nil {
			msg = describeError(s.err)
		}
		ui.Text(c, msg).FontSize(12.5).TextColor(ui.Hex("#fef2f2")).Grow(1).MinWidth(0)
		if s.status != statusConnecting && isAgentError(s.err) && ui.Button(c, locales.AgentSettings()).Clicked() {
			a.openAgentSettings()
		}
		if s.status != statusConnecting && ui.Button(c, locales.Reconnect()).Clicked() {
			a.reconnect(s)
		}
	})
}
