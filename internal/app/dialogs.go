package app

import (
	"finallyshell/internal/icons"
	"finallyshell/internal/widgets"
	"finallyshell/locales"

	"github.com/egoist/mygo/ui"
)

func (a *App) dialogs(c *ui.Context) {
	ui.Modal(c, &a.pwOpen, func() { a.passwordView(c) })
	a.passwordCancelled()
	if s := a.pendingHostKey(); s != nil {
		open := true
		ui.Modal(c, &open, func() { a.hostKeyView(c, s) })
		if !open && s.hostKeyQ != nil { // Escape or a click outside
			s.hostKeyQ.Answer <- false
			s.hostKeyQ = nil
		}
	}
	if d := a.fileDlg; d != nil {
		open := true
		ui.Modal(c, &open, func() { a.fileDialogView(c, d) })
		// Closed, or its session is gone.
		if !open || d.sess.sftp == nil {
			a.closeFileDialog(d)
		}
	}
	if q := a.replace; q != nil {
		open := true
		ui.Modal(c, &open, func() { a.replaceView(c, q) })
		if !open {
			a.replace = nil
		}
	}
	a.signalDialogs(c)
	a.sendAskDialog(c)
	a.traceDialogs(c)
	// The Connections page's names and questions (conntree.go).
	a.managerPromptView(c, &a.connTree)
	a.managerQuestionView(c, &a.connTree)
}

func (a *App) passwordView(c *ui.Context) {
	need := a.pwNeed
	if need == nil {
		return
	}
	ui.Column(c).Width(400).Gap(12).Children(func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(32, 32).Center().Radius(8).Background(theme.Accent.Alpha(0.12)).Shrink(0).Children(func() {
				ui.Icon(c, icons.Get("key-round")).FontSize(16).TextColor(theme.Accent)
			})
			ui.Column(c).Gap(1).Grow(1).MinWidth(0).Children(func() {
				ui.Text(c, need.title()).FontSize(15.5).Bold()
				widgets.Muted(c, need.who).FontSize(12.5).SingleLine().Ellipsis("…")
			})
		})
		if need.detail != "" || need.via != "" {
			ui.Column(c).Gap(2).Padding(6, 10).Radius(6).Background(colors.note).Children(func() {
				if need.detail != "" {
					widgets.Muted(c, need.detail).FontSize(12)
				}
				if need.via != "" {
					widgets.Muted(c, locales.PasswordOnTheWay(need.via)).FontSize(12)
				}
			})
		}
		if a.pwErr != nil {
			ui.Row(c).Gap(6).Padding(6, 10).Radius(6).Background(colors.dangerBanner).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, icons.Get("triangle-alert")).FontSize(13).TextColor(theme.Danger).Shrink(0)
				ui.Text(c, describeError(a.pwErr)).FontSize(12.5).TextColor(theme.Danger).Grow(1).MinWidth(0)
			})
		}
		submit := ui.TextInput(c, &a.pwText).Password().AutoFocus().Submitted()
		ui.Column(c).Gap(4).Children(func() {
			a.rememberBox(c, &a.pwRemember, need.passphrase)
			widgets.Muted(c, a.rememberNote(a.pwRemember)).FontSize(12)
		})
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			if ui.Button(c, locales.Cancel()).Clicked() {
				a.pwOpen = false
			}
			if ui.PrimaryButton(c, locales.Connect()).Clicked() {
				submit = true
			}
		})
		if submit {
			a.passwordEntered()
		}
	})
}

func (a *App) pendingHostKey() *Session {
	for _, s := range a.sessions {
		if s.hostKeyQ != nil {
			return s
		}
	}
	return nil
}

func (a *App) hostKeyView(c *ui.Context, s *Session) {
	q := s.hostKeyQ
	ui.Column(c).Width(470).Gap(12).Children(func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(32, 32).Center().Radius(8).Background(theme.Warning.Alpha(0.14)).Shrink(0).Children(func() {
				ui.Icon(c, icons.Get("key-round")).FontSize(16).TextColor(theme.Warning)
			})
			ui.Text(c, locales.HostKeyTitle()).FontSize(15.5).Bold()
		})
		ui.Text(c, locales.HostKeyBody(q.Host))
		ui.Column(c).Gap(4).Padding(10, 12).Radius(7).Background(colors.note).Border(1, colors.cardBorder).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				widgets.Muted(c, q.KeyType).FontSize(12).Bold().Grow(1)
				copied := a.isCopied(c, "hostkey:"+q.Fingerprint)
				cp := widgets.IconButton(c, "copy", locales.Copy()).Size(22, 22)
				if copied {
					cp = widgets.IconButton(c, "check", locales.Copy()).Size(22, 22)
				}
				if cp.Clicked() {
					c.WriteClipboard(q.Fingerprint)
					a.markCopied(c, "hostkey:"+q.Fingerprint)
				}
			})
			ui.Text(c, q.Fingerprint).Font("monospace").FontSize(12.5).Selectable()
		})
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			if ui.Button(c, locales.Reject()).Clicked() {
				q.Answer <- false
				s.hostKeyQ = nil
			}
			if ui.PrimaryButton(c, locales.TrustAndConnect()).Clicked() {
				q.Answer <- true
				s.hostKeyQ = nil
			}
		})
	})
}

func (a *App) replaceView(c *ui.Context, q *replaceQuestion) {
	ui.Column(c).Width(420).Gap(12).Children(func() {
		ui.Text(c, locales.ReplaceTitle()).FontSize(16).Bold()
		ui.Text(c, locales.ReplaceBody(q.count, q.dir))
		ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
			if ui.Button(c, locales.Cancel()).Clicked() {
				a.replace = nil
			}
			if ui.PrimaryButton(c, locales.Replace()).Clicked() {
				a.replace = nil
				q.yes()
			}
		})
	})
}
