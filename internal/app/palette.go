package app

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// The app has a light and a dark look, and shows the one of the system's
// appearance, or the one the user chose in Options › General, which
// forces the app's appearance (options_appearance.go). Each window picks
// its look at the start of each frame (useTheme), from the appearance
// MyGo gives the frame.

// newTheme is MyGo's theme t refined with modern surface hierarchy, crisp
// contrast, smoother corner radii, and CJK-ready font fallbacks.
func newTheme(t *ui.Theme) *ui.Theme {
	t.Spacing = 3
	t.FontSize = 13
	t.Radius = 6
	t.ScrollbarWidth = 6
	t.Font = "Microsoft YaHei UI, PingFang SC, Noto Sans CJK SC, WenQuanYi Zen Hei, system-ui"
	if t.Dark {
		t.Background = ui.Hex("#13151a")
		t.Surface = ui.Hex("#1c1f26")
		t.SurfaceHover = ui.Hex("#252932")
		t.SurfacePressed = ui.Hex("#2e3340")
		t.Border = ui.Hex("#2c313d")
		t.Text = ui.Hex("#eef2f6")
		t.TextMuted = ui.Hex("#8c96a8")
		t.Accent = ui.Hex("#3b82f6")
		t.AccentHover = ui.Hex("#60a5fa")
		t.AccentPressed = ui.Hex("#2563eb")
		t.AccentText = ui.Hex("#ffffff")
		t.Selection = ui.Hex("#3b82f6").Alpha(0.24)
		t.Focus = ui.Hex("#60a5fa")
		t.Success = ui.Hex("#22c55e")
		t.Warning = ui.Hex("#f59e0b")
		t.Danger = ui.Hex("#ef4444")
		t.Scrollbar = ui.RGBA(255, 255, 255, 0.16)
	} else {
		t.Background = ui.Hex("#ffffff")
		t.Surface = ui.Hex("#f4f6f9")
		t.SurfaceHover = ui.Hex("#e9edf3")
		t.SurfacePressed = ui.Hex("#dde3ec")
		t.Border = ui.Hex("#e2e6ee")
		t.Text = ui.Hex("#0f172a")
		t.TextMuted = ui.Hex("#64748b")
		t.Accent = ui.Hex("#2563eb")
		t.AccentHover = ui.Hex("#1d4ed8")
		t.AccentPressed = ui.Hex("#1e40af")
		t.AccentText = ui.Hex("#ffffff")
		t.Selection = ui.Hex("#2563eb").Alpha(0.14)
		t.Focus = ui.Hex("#3b82f6")
		t.Success = ui.Hex("#16a34a")
		t.Warning = ui.Hex("#d97706")
		t.Danger = ui.Hex("#dc2626")
		t.Scrollbar = ui.RGBA(15, 23, 42, 0.18)
	}
	return t
}

// The app's two themes, made once: the light one and the dark one.
var (
	lightTheme = newTheme(ui.LightTheme())
	darkTheme  = newTheme(ui.DarkTheme())
)

// theme and colors are the theme and the palette of the window being
// built. useTheme sets them at the start of each window's frame; every
// window builds on the UI thread, one at a time, and all show the same
// appearance.
var (
	theme  = lightTheme
	colors = &lightColors
)

// useTheme gives the frame c builds the app's theme for its appearance,
// and makes it, with its palette, theme and colors.
func useTheme(c *ui.Context) {
	theme, colors = lightTheme, &lightColors
	if c.Theme().Dark {
		theme, colors = darkTheme, &darkColors
	}
	c.SetTheme(theme)
}

// palette is the app's colors besides its theme's, for one appearance.
type palette struct {
	// sidebar is the calm surface of the side panel, tab strips, and
	// secondary toolbars.
	sidebar ui.Color
	// card and cardHover fill elevated cards inside panels; cardBorder
	// outlines them and cardHead tints compact card table headers.
	card, cardHover, cardBorder, cardHead ui.Color
	// line divides parts of a window: under tab strips and toolbars,
	// between toolbar groups, around the file editor's text.
	line ui.Color
	// rowLine is the fainter line between the rows of a list.
	rowLine ui.Color
	// frame outlines the side panel's cards and divides its halves.
	frame ui.Color
	// procTable and diskTable fill the side panel's tables; procHead
	// and procHeadText are the process table's header.
	procTable, diskTable   ui.Color
	procHead, procHeadText ui.Color
	// cpu, mem and swap fill the side panel's usage bars, with the
	// theme's text over them.
	cpu, mem, swap ui.Color
	// tx and rx are the upload and download speeds.
	tx, rx ui.Color
	// tableHead is the header row of the start page's table; note is the
	// box of details in a dialog; pill fills subtle badges and kbd tags.
	tableHead, note, pill ui.Color
	// dangerBanner and warningBanner fill the file editor's notes above
	// the text.
	dangerBanner, warningBanner ui.Color
	// problemText and warningText are the shortcuts page's notes on a
	// key: one that cannot be used, and a conflict.
	problemText, warningText ui.Color
	// activeLine is the line with the caret in the file editor, and
	// lineNumber its line numbers.
	activeLine, lineNumber ui.Color
}

var lightColors = palette{
	sidebar:       ui.Hex("#f5f7fa"),
	card:          ui.Hex("#ffffff"),
	cardHover:     ui.Hex("#f8fafc"),
	cardBorder:    ui.Hex("#e4e8f0"),
	cardHead:      ui.Hex("#f1f5f9"),
	line:          ui.Hex("#e5e9f0"),
	rowLine:       ui.Hex("#f1f5f9"),
	frame:         ui.Hex("#dce1eb"),
	procTable:     ui.Hex("#ffffff"),
	diskTable:     ui.Hex("#ffffff"),
	procHead:      ui.Hex("#eef2f8"),
	procHeadText:  ui.Hex("#475569"),
	cpu:           ui.Hex("#4ade80").Alpha(0.45),
	mem:           ui.Hex("#fb923c").Alpha(0.45),
	swap:          ui.Hex("#60a5fa").Alpha(0.42),
	tx:            ui.Hex("#ea580c"),
	rx:            ui.Hex("#16a34a"),
	tableHead:     ui.Hex("#f8fafc"),
	note:          ui.Hex("#f1f5f9"),
	pill:          ui.Hex("#e8edf5"),
	dangerBanner:  ui.Hex("#fef2f2"),
	warningBanner: ui.Hex("#fffbeb"),
	problemText:   ui.Hex("#b91c1c"),
	warningText:   ui.Hex("#a16207"),
	activeLine:    ui.Hex("#f4f6fa"),
	lineNumber:    ui.Hex("#94a3b8"),
}

// darkColors are lightColors tuned for the dark canvas (#13151a): subtle
// elevation steps between canvas, sidebar, and cards, with rich translucent
// bar fills that keep text crisp and readable.
var darkColors = palette{
	sidebar:       ui.Hex("#181b21"),
	card:          ui.Hex("#1e222a"),
	cardHover:     ui.Hex("#252a34"),
	cardBorder:    ui.Hex("#2b303c"),
	cardHead:      ui.Hex("#242832"),
	line:          ui.Hex("#272c36"),
	rowLine:       ui.Hex("#222630"),
	frame:         ui.Hex("#303644"),
	procTable:     ui.Hex("#1c2028"),
	diskTable:     ui.Hex("#1c2028"),
	procHead:      ui.Hex("#242934"),
	procHeadText:  ui.Hex("#94a3b8"),
	cpu:           ui.Hex("#22c55e").Alpha(0.38),
	mem:           ui.Hex("#f97316").Alpha(0.38),
	swap:          ui.Hex("#3b82f6").Alpha(0.42),
	tx:            ui.Hex("#fb923c"),
	rx:            ui.Hex("#4ade80"),
	tableHead:     ui.Hex("#1b1e25"),
	note:          ui.Hex("#222630"),
	pill:          ui.Hex("#272c38"),
	dangerBanner:  ui.Hex("#381c20"),
	warningBanner: ui.Hex("#352814"),
	problemText:   ui.Hex("#f87171"),
	warningText:   ui.Hex("#facc15"),
	activeLine:    ui.RGBA(255, 255, 255, 0.045),
	lineNumber:    ui.Hex("#64748b"),
}

// Colors that read on both backgrounds.
var (
	// folderColor is the app's own folder icon.
	folderColor = ui.Hex("#eab308")
	// The side panel's charts: upload and download, and latency.
	txChart, rxChart, latencyChart = ui.Hex("#fb923c"), ui.Hex("#34d399"), ui.Hex("#60a5fa")
)

// codeThemes are the file editor's colors on each theme: the editor's
// own, with the app's accent, and the line with the caret faint.
var codeThemes = [2]*editor.Theme{newCodeTheme(lightTheme, &lightColors), newCodeTheme(darkTheme, &darkColors)}

func newCodeTheme(t *ui.Theme, p *palette) *editor.Theme {
	th := editor.DefaultTheme(t)
	th.ActiveLine = p.activeLine
	th.LineNumber = p.lineNumber
	sel := float32(0.18)
	if t.Dark {
		sel = 0.35
	}
	th.Selection = t.Accent.Alpha(sel)
	th.InactiveSelection = t.Accent.Alpha(sel * 0.55)
	return th
}

// codeTheme is the file editor's colors in the window being built.
func codeTheme() *editor.Theme {
	if theme.Dark {
		return codeThemes[1]
	}
	return codeThemes[0]
}
