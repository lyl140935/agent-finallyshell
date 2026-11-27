// Package widgets holds small controls the app's views share. They keep
// no state of their own and take their colors from the window's theme.
package widgets

import (
	"math"
	"strconv"

	"finallyshell/internal/icons"

	"github.com/egoist/mygo/ui"
)

// IconButton is a small square button showing an icon, named by label,
// which is also its tooltip. Ask Clicked on what it returns.
func IconButton(c *ui.Context, icon, label string) ui.Element {
	return IconButtonBadge(c, icon, label, 0)
}

// IconButtonOnAccent is an IconButton styled for contrast over an accent
// surface (such as the selected row of a list).
func IconButtonOnAccent(c *ui.Context, icon, label string) ui.Element {
	t := c.Theme()
	b := ui.Box(c.Key(icon+"|"+label)).Size(22, 22).Center().Radius(5).
		Role(ui.RoleButton).Label(label).Tooltip(label).Cursor(ui.CursorPointer).Shrink(0)
	color := t.AccentText.Alpha(0.82)
	if b.Hovered() {
		b.Background(t.AccentText.Alpha(0.18))
		color = t.AccentText
	}
	b.Children(func() {
		ui.Icon(c, icons.Get(icon)).FontSize(14).TextColor(color)
	})
	return b
}

// ToggleIconButton is an IconButton that stays pressed while on, as a
// toggle button: tinted with the accent then. Ask Clicked on what it
// returns, and flip the value.
func ToggleIconButton(c *ui.Context, icon, label string, on bool) ui.Element {
	t := c.Theme()
	b := ui.Box(c.Key(icon+"|"+label)).Size(26, 26).Center().Radius(6).
		Role(ui.RoleToggleButton).Checked(on).Label(label).Tooltip(label).Cursor(ui.CursorPointer).Shrink(0)
	color := t.TextMuted
	switch {
	case on:
		b.Background(t.Accent.Alpha(0.15)).Border(1, t.Accent.Alpha(0.28))
		color = t.Accent
	case b.Hovered():
		b.Background(t.Text.Alpha(0.07))
		color = t.Text
	}
	b.Children(func() {
		ui.Icon(c, icons.Get(icon)).FontSize(15).TextColor(color)
	})
	return b
}

// IconButtonBadge is an IconButton with count in a small badge at its
// top right corner, none for 0.
func IconButtonBadge(c *ui.Context, icon, label string, count int) ui.Element {
	t := c.Theme()
	b := ui.Box(c.Key(icon+"|"+label)).Size(26, 26).Center().Radius(6).
		Role(ui.RoleButton).Label(label).Tooltip(label).Cursor(ui.CursorPointer).Shrink(0)
	color := t.TextMuted
	if b.Hovered() {
		b.Background(t.Text.Alpha(0.07))
		color = t.Text
	}
	b.Children(func() {
		ui.Icon(c, icons.Get(icon)).FontSize(15).TextColor(color)
		if count > 0 {
			text := strconv.Itoa(count)
			if count > 99 {
				text = "99+"
			}
			ui.Text(c, text).FontSize(9).Bold().TextColor(t.AccentText).Background(t.Accent).
				MinWidth(14).Height(14).Radius(7).PaddingX(3).TextAlign(ui.Center).
				Absolute().Top(-3).Right(-4).ZIndex(1).AccessHidden(true)
		}
	})
	return b
}

// Muted is text in the theme's secondary color.
func Muted(c *ui.Context, s string) ui.Element {
	return ui.Text(c, s).TextColor(c.Theme().TextMuted)
}

// chartColors are the colors of the bars and charts around what they
// show, for the window's theme: the track, the card surface, the outline
// and faint horizontal guide lines.
func chartColors(t *ui.Theme) (track, surface, border, grid ui.Color) {
	if t.Dark {
		return ui.Hex("#252933"), ui.Hex("#1c2028"), ui.Hex("#2c313d"), ui.RGBA(255, 255, 255, 0.05)
	}
	return ui.Hex("#edf1f7"), ui.Hex("#ffffff"), ui.Hex("#e2e7f0"), ui.RGBA(15, 23, 42, 0.055)
}

// UsageBar is a labeled bar filled to frac, from 0 to 1, with text over
// it, as FinalShell's CPU and memory bars.
func UsageBar(c *ui.Context, label string, frac float64, text string, fill ui.Color) {
	frac = math.Max(0, math.Min(1, frac))
	t := c.Theme()
	track, _, border, _ := chartColors(t)
	ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).Width(34).FontSize(12).TextColor(t.TextMuted).Shrink(0).SingleLine()
		ui.Box(c).Grow(1).Height(19).Radius(5).Background(track).Border(1, border).Clip().Children(func() {
			if frac > 0 {
				ui.Box(c).Absolute().Top(0).Left(0).Bottom(0).WidthPercent(float32(frac * 100)).
					Radius(4).Background(fill)
			}
			ui.Row(c).Fill().PaddingX(6).AlignItems(ui.Center).ZIndex(1).Children(func() {
				ui.Text(c, text).FontSize(11.5).SingleLine()
			})
		})
	})
}

// Sparkline draws series as rounded bars side by side, the newest on the
// right, in a rounded card room for n samples wide, with subtle guide
// lines and a peak badge.
func Sparkline(c *ui.Context, n int, series [][]float64, colors []ui.Color, format func(float64) string) {
	peak := 0.0
	for _, s := range series {
		for _, v := range s {
			peak = math.Max(peak, v)
		}
	}
	t := c.Theme()
	_, surface, border, grid := chartColors(t)
	ui.Box(c).Height(44).Radius(6).Background(surface).Border(1, border).Clip().Draw(func(p *ui.Painter, r ui.Rect) {
		// Subtle horizontal reference lines at 33% and 66%.
		for _, f := range [...]float32{0.34, 0.67} {
			y := r.Y + r.H*f
			p.Line(r.X+1, y, r.X+r.W-1, y, 1, grid)
		}
		if peak <= 0 {
			return
		}
		padX := float32(3)
		padBottom := float32(2)
		innerW := r.W - 2*padX
		innerH := r.H - 6
		step := innerW / float32(n)
		for si, s := range series {
			for i, v := range s {
				if v <= 0 {
					continue
				}
				x := r.X + padX + float32(n-len(s)+i)*step
				h := max(float32(v/peak)*innerH, 1.5)
				w := max(step*0.62, 1.5)
				if len(series) > 1 {
					w = max(step*0.42, 1.2)
					x += float32(si) * step * 0.45
				}
				bar := ui.Rect{X: x, Y: r.Y + r.H - padBottom - h, W: w, H: h}
				rad := min(w/2, 1.5)
				p.FillRadii(bar, [4]float32{rad, rad, 0, 0}, colors[si])
			}
		}
	}).Children(func() {
		ui.Text(c, format(peak)).FontSize(10).TextColor(t.TextMuted).Absolute().Top(3).Left(4).
			Padding(0, 4).Radius(4).Background(surface.Alpha(0.88)).ZIndex(1)
	})
}

// Field is a form row: a label, then what fn builds.
func Field(c *ui.Context, label string, fn func()) {
	ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).Width(84).Shrink(0)
		ui.Row(c).Grow(1).Gap(8).Children(fn)
	})
}

// StatusDot is a small colored circle with a soft translucent outer ring.
func StatusDot(c *ui.Context, color ui.Color) ui.Element {
	return ui.Box(c).Size(10, 10).Center().Radius(5).Background(color.Alpha(0.2)).Shrink(0).Children(func() {
		ui.Box(c).Size(6, 6).Radius(3).Background(color)
	})
}

// MiddleEllipsis shortens s by its middle, with an ellipsis, to fit in
// width DIPs at the font size size, as a long path keeps its start and
// its last folder.
func MiddleEllipsis(c *ui.Context, s string, width, size float32) string {
	fits := func(t string) bool {
		w, _ := c.MeasureText(0, ui.Span{Text: t, Size: size})
		return w <= width
	}
	if fits(s) {
		return s
	}
	r := []rune(s)
	cut := func(keep int) string {
		head := (keep + 1) / 2
		return string(r[:head]) + "…" + string(r[len(r)-(keep-head):])
	}
	lo, hi := 0, len(r)-1 // the runes kept
	for lo < hi {
		mid := (lo + hi + 1) / 2
		if fits(cut(mid)) {
			lo = mid
		} else {
			hi = mid - 1
		}
	}
	return cut(lo)
}

// MiddleText is s on one line, in a box that grows to the room its row
// leaves, shortened by its middle (MiddleEllipsis) to the width the box
// had in the last frame. Style the box with what it returns; padding
// goes on the text, as pad DIPs on each side.
func MiddleText(c *ui.Context, s string, size, pad float32) ui.Element {
	box := ui.Box(c).Grow(1).MinWidth(0).Clip()
	text := s
	if w := box.Bounds().W - 2*pad - 1; w > 0 {
		text = MiddleEllipsis(c, s, w, size)
	}
	box.Children(func() {
		ui.Text(c, text).FontSize(size).SingleLine().PaddingX(pad)
	})
	return box
}
