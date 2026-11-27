package app

import (
	"fmt"
	"math"

	"finallyshell/internal/icons"
	"finallyshell/internal/monitor"
	"finallyshell/internal/widgets"
	"finallyshell/locales"

	"github.com/egoist/mygo/ui"
)

// monitorPanel shows the active session's server, as FinalShell's left
// column does: the skeleton for a new tab. Its context menu chooses the
// parts that show (monitorparts.go). A local terminal has no server: a
// line says what it is.
func (a *App) monitorPanel(c *ui.Context) {
	s := a.connSession()
	if s != nil && s.isNewTab() {
		s = nil
	}
	ui.Scroll(c).Fill().ContextMenu(a.monitorMenu).Children(func() {
		if s.isLocal() {
			localMonitor(c)
			return
		}
		a.serverView(c, s)
	})
}

// serverView is a server as the side panel shows it: its IP, the System
// info button, and its stats, without the parts the user hid. Without a
// session, or before the first stats, it is the skeleton FinalShell
// shows: dashes and empty bars.
func (a *App) serverView(c *ui.Context, s *Session) {
	ui.Column(c).FillWidth().Padding(6, 8, 8, 8).Gap(6).Children(func() {
		// Server identity card: IP, copy action with feedback, and System info trigger.
		ui.Column(c).FillWidth().Padding(6, 9).Gap(5).Radius(7).
			Background(colors.card).Border(1, colors.cardBorder).Children(func() {
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ip := "-"
				if s != nil {
					ip = s.ip
					if ip == "" {
						ip = s.Host.Addr
					}
				}
				ui.Text(c, "IP "+ip).FontSize(12.5).Bold().SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
				if s != nil {
					copied := a.isCopied(c, "ip:"+ip)
					cp := ui.Row(c.Key("copy-ip")).Gap(3).Padding(2, 6).Radius(4).AlignItems(ui.Center).
						Cursor(ui.CursorPointer).Shrink(0)
					if copied {
						cp.Background(theme.Success.Alpha(0.14))
					} else if cp.Hovered() {
						cp.Background(theme.Accent.Alpha(0.12))
					}
					cp.Children(func() {
						if copied {
							ui.Icon(c, icons.Get("check")).FontSize(11).TextColor(theme.Success)
							ui.Text(c, locales.Copy()).FontSize(11.5).TextColor(theme.Success).SingleLine()
						} else {
							ui.Text(c, locales.Copy()).FontSize(11.5).TextColor(theme.Accent).SingleLine()
						}
					})
					if cp.Clicked() {
						c.WriteClipboard(ip)
						a.markCopied(c, "ip:"+ip)
					}
				}
			})
			a.sysInfoButton(c, s)
		})
		var st *monitor.Stats
		switch {
		case s == nil:
		case s.status != statusConnected:
			widgets.Muted(c, s.statusText()).FontSize(12).PaddingX(2)
		case !execAllowed(s.Host):
			widgets.Muted(c, locales.MonitorOff()).FontSize(12).PaddingX(2)
		case !s.stats.OK:
			ui.Row(c).Gap(6).AlignItems(ui.Center).PaddingX(2).Children(func() {
				ui.Spinner(c).FontSize(11)
				widgets.Muted(c, locales.ReadingServerInfo()).FontSize(12)
			})
		default:
			st = &s.stats
		}
		serverStats(c, st, a.monitorHidden(), a.netPicker(s), a.openProcesses)
	})
}

// serverStats shows st, or the skeleton for nil, without the parts in
// hidden, or the hint to the panel's menu when every part is; net is the
// choice of network interfaces, and a click on the process list calls
// openProcs.
func serverStats(c *ui.Context, st *monitor.Stats, hidden hiddenParts, net netPicker, openProcs func()) {
	if hidden.none() {
		monitorHint(c)
		return
	}
	if st == nil {
		if hidden.shows(partUptime) {
			uptimeCard(c, locales.UptimeUnknown(), locales.LoadAverage("-"))
		}
		if hidden.shows(partCPU) {
			ui.Column(c).FillWidth().Gap(5).Children(func() {
				widgets.UsageBar(c, locales.Cpu(), 0, "0%", colors.cpu)
				widgets.UsageBar(c, locales.Memory(), 0, "0%", colors.mem)
				widgets.UsageBar(c, locales.Swap(), 0, "0%", colors.swap)
			})
		}
		if hidden.shows(partProcesses) {
			procTable(c, nil, nil)
		}
		if hidden.shows(partNetwork) {
			ui.Column(c).FillWidth().Gap(4).Children(func() {
				netRow(c, 0, 0, "", "", nil)
				widgets.Sparkline(c, monitor.HistoryLen, nil, nil, formatBytes)
			})
		}
		if hidden.shows(partLatency) {
			ui.Column(c).FillWidth().Gap(4).Children(func() {
				latencyRow(c, "-")
				widgets.Sparkline(c, monitor.HistoryLen, nil, nil, formatMillis)
			})
		}
		if hidden.shows(partDisks) {
			diskTable(c, nil)
		}
		return
	}
	if hidden.shows(partUptime) {
		uptimeCard(c, locales.UptimeDays(int(st.Uptime.Hours()/24)), locales.LoadAverage(fmt.Sprintf("%.2f, %.2f, %.2f", st.Load[0], st.Load[1], st.Load[2])))
	}
	if hidden.shows(partCPU) {
		ui.Column(c).FillWidth().Gap(5).Children(func() {
			widgets.UsageBar(c, locales.Cpu(), st.CPU/100, fmt.Sprintf("%.0f%%", st.CPU), colors.cpu)
			widgets.UsageBar(c, locales.Memory(), ratio(st.MemUsed, st.MemTotal), usage(st.MemUsed, st.MemTotal), colors.mem)
			widgets.UsageBar(c, locales.Swap(), ratio(st.SwapUsed, st.SwapTotal), usage(st.SwapUsed, st.SwapTotal), colors.swap)
		})
	}
	if hidden.shows(partProcesses) {
		procTable(c, st.Procs, openProcs)
	}
	if hidden.shows(partNetwork) {
		ui.Column(c).FillWidth().Gap(4).Children(func() {
			netGraph(c, st, net)
		})
	}
	if hidden.shows(partLatency) {
		ui.Column(c).FillWidth().Gap(4).Children(func() {
			latencyRow(c, formatLatency(st.Latency))
			widgets.Sparkline(c, monitor.HistoryLen, [][]float64{st.LatHist}, []ui.Color{latencyChart}, formatMillis)
		})
	}
	if hidden.shows(partDisks) {
		diskTable(c, st.Disks)
	}
}

func uptimeCard(c *ui.Context, uptime, load string) {
	ui.Column(c).FillWidth().Padding(5, 9).Gap(2).Radius(6).
		Background(colors.card).Border(1, colors.cardBorder).Children(func() {
		ui.Text(c, uptime).FontSize(12).SingleLine().Ellipsis("…")
		ui.Text(c, load).FontSize(11.5).TextColor(theme.TextMuted).SingleLine().Ellipsis("…")
	})
}

func formatMillis(v float64) string { return fmt.Sprintf("%.0f", v) }

// netRow is the speeds above the network graph and, at the right, label:
// the button of the interfaces' menu when there is a menu.
func netRow(c *ui.Context, tx, rx float64, label, tip string, menu func(m *ui.Menu)) {
	ui.Row(c).Gap(8).AlignItems(ui.Center).PaddingX(2).Children(func() {
		ui.Text(c, "↑ "+formatBytes(tx)).FontSize(12).TextColor(colors.tx).Shrink(0)
		ui.Text(c, "↓ "+formatBytes(rx)).FontSize(12).TextColor(colors.rx).Shrink(0)
		ui.Spacer(c)
		if menu != nil {
			netLabelButton(c, label, tip, menu)
		} else {
			widgets.Muted(c, label).FontSize(11.5)
		}
	})
}

func latencyRow(c *ui.Context, latency string) {
	ui.Row(c).Gap(8).AlignItems(ui.Center).PaddingX(2).Children(func() {
		ui.Text(c, latency).FontSize(12).Bold().TextColor(theme.Accent)
		ui.Spacer(c)
		widgets.Muted(c, locales.Latency()).FontSize(11.5)
	})
}

func ratio(a, b uint64) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b)
}

func usage(used, total uint64) string {
	return fmt.Sprintf("%.0f%%  %s/%s", 100*ratio(used, total), formatBytes(float64(used)), formatBytes(float64(total)))
}

// procTable is the processes using the most memory; a click opens the
// process manager with open, when it is not nil.
func procTable(c *ui.Context, procs []monitor.Proc, open func()) {
	headText := colors.procHeadText
	table := ui.Column(c).Radius(6).Clip().Border(1, colors.cardBorder).Background(colors.procTable)
	if open != nil {
		table.Cursor(ui.CursorPointer).Tooltip(locales.OpenProcesses()).Role(ui.RoleButton).Label(locales.OpenProcesses())
		if table.Hovered() {
			table.Border(1, theme.Accent.Alpha(0.5))
		}
		if table.Clicked() {
			open()
		}
	}
	table.Children(func() {
		ui.Row(c).Background(colors.procHead).PaddingX(7).Height(20).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(colors.cardBorder).Children(func() {
			ui.Text(c, locales.Memory()).Width(52).TextColor(headText).FontSize(11.5).Bold()
			ui.Text(c, locales.Cpu()).Width(38).TextColor(headText).FontSize(11.5).Bold()
			ui.Text(c, locales.Command()).TextColor(headText).FontSize(11.5).Bold().Grow(1).MinWidth(0)
			if open != nil {
				ui.Icon(c, icons.Get("chevron-right")).FontSize(12).TextColor(headText.Alpha(0.7)).Shrink(0)
			}
		})
		for i, p := range procs {
			r := ui.Row(c.Key(i)).PaddingX(7).Height(19).AlignItems(ui.Center)
			if i > 0 {
				r.BorderWidth(1, 0, 0, 0).BorderColor(colors.rowLine)
			}
			r.Children(func() {
				ui.Text(c, formatBytes(float64(p.RSS))).Width(52).FontSize(11.5)
				ui.Text(c, fmt.Sprintf("%.1f", p.CPU)).Width(38).FontSize(11.5).TextColor(theme.TextMuted)
				ui.Text(c, p.Name).FontSize(11.5).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
			})
		}
	})
}

func diskTable(c *ui.Context, disks []monitor.Disk) {
	ui.Column(c).Radius(6).Clip().Border(1, colors.cardBorder).Background(colors.diskTable).Children(func() {
		ui.Row(c).Background(colors.cardHead).PaddingX(7).Height(20).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(colors.cardBorder).Children(func() {
			ui.Text(c, locales.DiskPath()).Grow(1).FontSize(11.5).Bold().TextColor(colors.procHeadText)
			ui.Text(c, locales.DiskFreeSize()).FontSize(11.5).Bold().TextColor(colors.procHeadText)
		})
		for i, d := range disks {
			usedFrac := 0.0
			if d.Size > 0 && d.Size >= d.Avail {
				usedFrac = math.Max(0, math.Min(1, float64(d.Size-d.Avail)/float64(d.Size)))
			}
			barColor := theme.Accent
			switch {
			case usedFrac >= 0.9:
				barColor = theme.Danger
			case usedFrac >= 0.75:
				barColor = theme.Warning
			}
			item := ui.Column(c.Key(i)).Padding(3, 7, 4, 7).Gap(2)
			if i > 0 {
				item.BorderWidth(1, 0, 0, 0).BorderColor(colors.rowLine)
			}
			item.Children(func() {
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Text(c, d.Mount).FontSize(11.5).SingleLine().Ellipsis("…").Grow(1).MinWidth(0)
					ui.Text(c, formatBytes(float64(d.Avail))+"/"+formatBytes(float64(d.Size))).FontSize(11.5).TextColor(theme.TextMuted).Shrink(0)
				})
				ui.Box(c).FillWidth().Height(3).Radius(1.5).Background(colors.pill).Clip().Children(func() {
					if usedFrac > 0 {
						ui.Box(c).Absolute().Top(0).Left(0).Bottom(0).WidthPercent(float32(usedFrac * 100)).Radius(1.5).Background(barColor)
					}
				})
			})
		}
	})
}

// sessionPanel is the list of open sessions: the vertical tabs, or the
// saved connections on the other page of the panel (conntree.go).
func (a *App) sessionPanel(c *ui.Context) {
	ui.Column(c).Fill().BorderWidth(1, 0, 0, 0).BorderColor(colors.line).Children(func() {
		a.leftPanelHeader(c)
		if a.left.page == leftConnections {
			a.connectionPage(c)
			return
		}
		// No Key: with one, the list follows the chosen session by it, and
		// chooses none once that session is gone, even though a.active
		// already holds the neighbor closeSession picked, which is on the
		// same row. a.active is the app's: closeSession and moveSessions
		// keep it on the right row.
		a.sessList.Selected = &a.active
		a.sessList.Label = func(i int) string { return listLabel(a.sessions[i]) }
		a.sessList.Reorder = a.moveSessions
		// A row asks to close its session, which closes once the list is
		// built: closing it in the row would leave the rows after it to
		// build with fewer sessions than the list was given.
		var closing *Session
		ui.List(c, &a.sessList, len(a.sessions), func(i int) {
			if a.sessionRow(c, a.sessions[i], i == a.active) {
				closing = a.sessions[i]
			}
		}).Grow(1).Padding(2, 6, 6, 6).Children(func() {
			if len(a.sessions) == 0 {
				widgets.Muted(c, locales.NoSessions()).Padding(10, 10).FontSize(12.5)
			}
		})
		a.renameKey(c)
		if closing != nil {
			a.closeSession(closing)
		}
	})
}

// sessionCount is the number of sessions, local terminals included, new
// tabs and panel rows left out.
func (a *App) sessionCount() int {
	n := 0
	for _, s := range a.sessions {
		if !s.isNewTab() {
			n++
		}
	}
	return n
}

// sessionRow is the tab of s. It reports whether the user closed it.
func (a *App) sessionRow(c *ui.Context, s *Session, active bool) (closed bool) {
	if s.isPanelTab() {
		return a.panelRow(c, s, active)
	}
	row := ui.Row(c).Gap(8).Padding(6, 6, 6, 9).Radius(6).AlignItems(ui.Center)
	hovered := row.Hovered()
	if !active && hovered {
		row.Background(theme.Text.Alpha(0.05))
	}
	if s.isNewTab() {
		row.ContextMenu(func(m *ui.Menu) {
			if m.Item(locales.Close()).Danger().Chosen() {
				closed = true
			}
		})
		row.Children(func() {
			// As wide as a status dot, so that the names line up.
			ui.Box(c).Size(10, 10).Center().Shrink(0).Children(func() {
				ui.Icon(c, icons.Get("app-window")).FontSize(13).TextColor(rowSubColor(active))
			})
			closed = rowText(c, locales.NewTab(), locales.NotConnected(), active, hovered) || closed
		})
		return closed
	}
	row.ContextMenu(func(m *ui.Menu) {
		if m.Item(locales.Reconnect()).Chosen() {
			a.reconnect(s)
		}
		if m.Item(locales.DuplicateSession()).Chosen() {
			// In a tab of its own, though a new tab is selected.
			if s.isLocal() {
				a.openLocal(nil)
			} else {
				a.openSessionIn(nil, s.Host)
			}
		}
		if m.Item(locales.Disconnect()).Disabled(s.status != statusConnected && s.status != statusConnecting).Chosen() {
			a.transfers.cancelSession(s)
			s.disconnect()
			s.status, s.err = statusClosed, nil
		}
		m.Separator()
		a.paneMenu(m, s)
		m.Separator()
		a.renameMenu(m, s)
		m.Separator()
		if m.Item(locales.Close()).Danger().Chosen() {
			closed = true
		}
	})
	// RowDoubleClicked, not DoubleClicked: that makes this row clickable,
	// and the press goes to the innermost clickable element, so the
	// list's row, which chooses the session, would never see a click.
	renaming := a.renaming(s)
	if row.RowDoubleClicked() && !renaming && s.status != statusConnected && s.status != statusConnecting {
		a.reconnect(s)
	}
	if s.name != "" && !renaming {
		row.Tooltip(renamedTooltip(s))
	}
	row.Children(func() {
		sessionMark(c, s, active)
		sub := s.target()
		switch {
		case s.status != statusConnected:
			sub = s.statusText()
		case s.isLocal() && s.programTitle() != "":
			sub = s.programTitle() // the program's own, as a terminal app's tab
		}
		name := func() { a.sessionName(c, s, active) }
		if renaming {
			name = func() { a.renameField(c, active) }
		}
		closed = rowLines(c, name, sub, active, hovered) || closed
	})
	return closed
}

// rowText is the name and the line under it of a session row, and its
// close button, which shows on the selected row and the row hovered. It
// reports whether the button was clicked.
func rowText(c *ui.Context, name, sub string, active, hovered bool) bool {
	return rowLines(c, func() { rowName(c, name, active) }, sub, active, hovered)
}

// rowLines is rowText with its name line built by name: the field of a
// row being renamed (rename.go).
func rowLines(c *ui.Context, name func(), sub string, active, hovered bool) bool {
	ui.Column(c).Grow(1).MinWidth(0).Gap(1).Children(func() {
		name()
		ui.Text(c, sub).FontSize(11.5).SingleLine().Ellipsis("…").TextColor(rowSubColor(active))
	})
	var closeBtn ui.Element
	if active {
		closeBtn = widgets.IconButtonOnAccent(c, "x", locales.CloseSession()).Size(20, 20)
	} else {
		closeBtn = widgets.IconButton(c, "x", locales.CloseSession()).Size(20, 20)
	}
	if !hovered && !active {
		closeBtn.Invisible()
	}
	return closeBtn.Clicked()
}

// rowName is the name line of a session row.
func rowName(c *ui.Context, name string, active bool) ui.Element {
	t := ui.Text(c, name).SingleLine().Ellipsis("…")
	if active {
		t.Bold()
	}
	return t
}

func rowSubColor(active bool) ui.Color {
	if active {
		return theme.AccentText.Alpha(0.82)
	}
	return theme.TextMuted
}
