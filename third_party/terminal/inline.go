package terminal

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/plugins/terminal/internal/vt"
	"github.com/egoist/mygo/ui"
)

// InlineConfig configures live inline (Agent) interaction directly inside the
// terminal's own grid and scrollback without making the view read-only.
type InlineConfig struct {
	Active      bool
	AcceptInput bool
	Placeholder string
	CursorColor ui.Color
	OnSubmit    func(text string)
	OnCancel    func()
}

type inlineState struct {
	cfg InlineConfig

	draft         []rune
	draftPos      int
	draftShown    bool
	draftStartRow int

	hasPrompt bool
	promptVT  string
	promptX   int

	slotActive    bool
	slotAbsRow    int
	slotRows      int
	slotBelowLine bool

	dirtyView bool
}

// SetInlineConfig updates the terminal's live inline mode. Switching modes
// never changes scrollback position and never leaks inline input to the shell.
func (t *Terminal) SetInlineConfig(cfg InlineConfig) {
	t.mu.Lock()
	prev := t.inline.cfg
	t.inline.cfg = cfg
	changed := prev.Active != cfg.Active || prev.AcceptInput != cfg.AcceptInput ||
		prev.Placeholder != cfg.Placeholder || prev.CursorColor != cfg.CursorColor
	if t.term != nil && !t.term.AltScreen() {
		switch {
		case prev.Active && !cfg.Active:
			if t.inline.draftShown {
				t.eraseDraftLocked()
			}
			if t.inline.slotActive && t.inline.slotBelowLine {
				t.setSlotLocked(0)
			}
		case !prev.Active && cfg.Active:
			if cfg.AcceptInput && len(t.inline.draft) > 0 && !t.inline.slotActive {
				t.renderDraftLocked(false)
			}
		case cfg.Active && prev.AcceptInput && !cfg.AcceptInput:
			if t.inline.draftShown {
				t.eraseDraftLocked()
			}
		case cfg.Active && !prev.AcceptInput && cfg.AcceptInput:
			if len(t.inline.draft) > 0 && !t.inline.slotActive {
				t.renderDraftLocked(false)
			}
		}
	}
	t.mu.Unlock()
	if changed {
		t.redraw()
	}
}

// ClearInlineDraft erases any uncommitted inline draft from the prompt row and
// clears its buffer.
func (t *Terminal) ClearInlineDraft() {
	t.mu.Lock()
	if t.inline.draftShown && t.term != nil && !t.term.AltScreen() {
		t.eraseDraftLocked()
	}
	t.inline.draft, t.inline.draftPos = nil, 0
	t.mu.Unlock()
	t.redraw()
}

// InlineDraft returns the uncommitted text currently typed in inline mode.
func (t *Terminal) InlineDraft() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.inline.draft)
}

func (t *Terminal) inlineActive() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.inline.cfg.Active
}

func (t *Terminal) inlineAcceptInput() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.inline.cfg.Active && t.inline.cfg.AcceptInput && t.term != nil && !t.term.AltScreen()
}

func (t *Terminal) inlineVisual() (active, accept, empty bool, placeholder string, cursorColor ui.Color) {
	t.mu.Lock()
	defer t.mu.Unlock()
	in := &t.inline
	return in.cfg.Active, in.cfg.AcceptInput, len(in.draft) == 0, in.cfg.Placeholder, in.cfg.CursorColor
}

// InsertQuestion commits a user question onto the current prompt row in the
// terminal's primary screen and restores the live shell prompt on the next row.
// Returns false while on the alternate screen so callers can defer it.
func (t *Terminal) InsertQuestion(question string) bool {
	if question == "" {
		return true
	}
	t.mu.Lock()
	if t.term == nil || t.term.AltScreen() {
		t.mu.Unlock()
		return false
	}
	sb := t.term.Scrollbar()
	wasScrolled := !t.term.AtBottom()
	oldOff := int(sb.Offset)
	if t.inline.draftShown {
		t.eraseDraftLocked()
	}
	if t.inline.slotActive && t.inline.slotBelowLine {
		t.collapseSlotLocked()
	}
	t.snapshotPromptLocked()
	promptVT, promptX := t.inline.promptVT, t.inline.promptX
	t.inline.hasPrompt = false
	var b strings.Builder
	b.WriteString("\r\x1b[J")
	if promptVT != "" {
		b.WriteString(promptVT)
	} else {
		b.WriteString("$ ")
	}
	b.WriteString(normalizeTranscript(question))
	b.WriteString("\r\n")
	if promptVT != "" {
		b.WriteString(promptVT)
		writeCursorCol(&b, promptX)
	}
	t.term.Write([]byte(b.String()))
	if wasScrolled {
		t.term.ScrollToRow(oldOff)
	}
	t.mu.Unlock()
	t.redraw()
	return true
}

// InsertTranscript inserts text into the terminal's primary screen immediately
// above the live prompt row, preserving the prompt and cursor position below it.
// Returns false while on the alternate screen so callers can defer it.
func (t *Terminal) InsertTranscript(text string) bool {
	if text == "" {
		return true
	}
	t.mu.Lock()
	if t.term == nil || t.term.AltScreen() {
		t.mu.Unlock()
		return false
	}
	sb := t.term.Scrollbar()
	wasScrolled := !t.term.AtBottom()
	oldOff := int(sb.Offset)
	hadDraft := t.inline.draftShown
	if hadDraft {
		t.eraseDraftLocked()
	}
	if t.inline.slotActive && t.inline.slotBelowLine {
		t.collapseSlotLocked()
	}
	t.snapshotPromptLocked()
	promptVT, promptX := t.inline.promptVT, t.inline.promptX
	t.inline.hasPrompt = false
	var b strings.Builder
	b.WriteString("\r\x1b[J")
	b.WriteString(normalizeTranscript(text))
	b.WriteString("\r\n")
	if promptVT != "" {
		b.WriteString(promptVT)
		writeCursorCol(&b, promptX)
	}
	t.term.Write([]byte(b.String()))
	if hadDraft && t.inline.cfg.Active && t.inline.cfg.AcceptInput && len(t.inline.draft) > 0 {
		t.renderDraftLocked(false)
	}
	if wasScrolled {
		t.term.ScrollToRow(oldOff)
	}
	t.mu.Unlock()
	t.redraw()
	return true
}

// SetInlineSlot reserves rows in the terminal's scrollback/screen history for
// an embedded inline control block (such as command approval or status). Passing
// rows == 0 collapses the reserved rows and restores the live prompt.
func (t *Terminal) SetInlineSlot(rows int) {
	t.mu.Lock()
	changed := t.setSlotLocked(max(0, rows))
	t.mu.Unlock()
	if changed {
		t.redraw()
	}
}

func (t *Terminal) setSlotLocked(rows int) bool {
	if t.term == nil || t.term.AltScreen() {
		return false
	}
	in := &t.inline
	if rows == 0 {
		if !in.slotActive {
			return false
		}
		sb := t.term.Scrollbar()
		wasScrolled := !t.term.AtBottom()
		oldOff := int(sb.Offset)
		if in.slotBelowLine {
			t.collapseSlotLocked()
		} else {
			in.slotActive, in.slotRows, in.slotBelowLine = false, 0, false
		}
		if wasScrolled {
			t.term.ScrollToRow(oldOff)
		}
		return true
	}
	if in.slotActive && in.slotRows == rows {
		return false
	}
	sb := t.term.Scrollbar()
	wasScrolled := !t.term.AtBottom()
	oldOff := int(sb.Offset)
	if in.slotActive && !in.slotBelowLine {
		if rows <= in.slotRows {
			return false
		}
		// Shell output already intervened below the old slot; allocate a fresh
		// slot at the current bottom so an expanded editor never overlaps text.
		in.slotActive, in.slotRows, in.slotBelowLine = false, 0, false
	}
	if in.draftShown {
		t.eraseDraftLocked()
	}
	if in.slotActive {
		_, termRows := t.term.Size()
		startY := in.slotAbsRow - int(sb.Total-sb.Len)
		if startY < 0 {
			startY = 0
			in.slotAbsRow = int(sb.Total - sb.Len)
		} else if startY >= termRows {
			startY = termRows - 1
		}
		t.term.Write([]byte(fmt.Sprintf("\x1b[%d;1H\x1b[J", startY+1)))
	} else {
		t.snapshotPromptLocked()
		t.term.Write([]byte("\r\x1b[J"))
		_, cy := t.term.Cursor()
		sb = t.term.Scrollbar()
		in.slotAbsRow = int(sb.Total-sb.Len) + cy
	}
	if rows > 1 {
		t.term.Write([]byte(strings.Repeat("\r\n", rows-1)))
	}
	in.slotActive, in.slotRows, in.slotBelowLine = true, rows, true
	if wasScrolled {
		t.term.ScrollToRow(oldOff)
	}
	return true
}

// collapseSlotLocked reclaims a tail slot's reserved blank rows and restores
// the saved shell prompt where the slot started. t.mu is held.
func (t *Terminal) collapseSlotLocked() {
	in := &t.inline
	if !in.slotActive || !in.slotBelowLine || t.term == nil {
		in.slotActive, in.slotRows, in.slotBelowLine = false, 0, false
		return
	}
	sb := t.term.Scrollbar()
	_, termRows := t.term.Size()
	startY := in.slotAbsRow - int(sb.Total-sb.Len)
	startY = max(0, min(startY, termRows-1))
	var b strings.Builder
	fmt.Fprintf(&b, "\x1b[%d;1H\x1b[J", startY+1)
	if in.hasPrompt && in.promptVT != "" {
		b.WriteString(in.promptVT)
		writeCursorCol(&b, in.promptX)
	}
	t.term.Write([]byte(b.String()))
	in.slotActive, in.slotRows, in.slotBelowLine = false, 0, false
	in.hasPrompt = false
}

// InlineSlotRect returns the reserved inline slot's rectangle in DIPs relative
// to the terminal view. The rectangle moves strictly with the terminal's
// scrollback offset (without viewport clamping) so it clips smoothly at the
// top and bottom edges of the terminal.
func (t *Terminal) InlineSlotRect() (at ui.Rect, visible bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	v := t.v
	in := &t.inline
	if v == nil || v.scale <= 0 || t.term == nil || t.term.AltScreen() || !in.slotActive || in.slotRows <= 0 {
		return ui.Rect{}, false
	}
	sb := t.term.Scrollbar()
	viewRow := in.slotAbsRow - int(sb.Offset)
	if viewRow+in.slotRows <= 0 || viewRow >= v.rows {
		return ui.Rect{}, false
	}
	at = ui.Rect{
		X: float32(v.ox) / v.scale,
		Y: float32(v.oy+viewRow*v.cellH) / v.scale,
		W: float32(v.cols*v.cellW) / v.scale,
		H: float32(in.slotRows*v.cellH) / v.scale,
	}
	return at, true
}

// CellHeight returns the height of one terminal cell row in DIPs, or 0 before
// the view has been laid out.
func (t *Terminal) CellHeight() float32 {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.v == nil || t.v.scale <= 0 || t.v.cellH <= 0 {
		return 0
	}
	return float32(t.v.cellH) / t.v.scale
}

// CursorCell returns the live cursor cell in DIPs relative to the view.
func (t *Terminal) CursorCell() (at ui.Rect, visible bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	v := t.v
	if v == nil || v.scale <= 0 || t.term == nil || t.term.AltScreen() {
		return ui.Rect{}, false
	}
	x, y := t.term.Cursor()
	sb := t.term.Scrollbar()
	y += int(sb.Total) - int(sb.Len) - int(sb.Offset)
	if x < 0 || x >= v.cols || y < 0 || y >= v.rows || y >= int(sb.Len) {
		return ui.Rect{}, false
	}
	at = ui.Rect{
		X: float32(v.ox+x*v.cellW) / v.scale, Y: float32(v.oy+y*v.cellH) / v.scale,
		W: float32(v.cellW) / v.scale, H: float32(v.cellH) / v.scale,
	}
	return at, at.X < v.size[0] && at.Y < v.size[1]
}

// ScrollInput forwards wheel/trackpad scroll events from an embedded inline
// control block to the terminal's own scroll handler.
func (t *Terminal) ScrollInput(ev ui.InputEvent) bool {
	v := t.v
	return ev.Kind == ui.InputScroll && v != nil && v.scroll(ev)
}

// prepareExternalWriteLocked ensures incoming shell PTY output lands cleanly
// after any active inline slot and without colliding with an uncommitted draft.
// t.mu is held.
func (t *Terminal) prepareExternalWriteLocked() (hadDraft bool) {
	in := &t.inline
	if t.term == nil || t.term.AltScreen() {
		return false
	}
	if in.draftShown {
		t.eraseDraftLocked()
		hadDraft = true
	}
	if in.slotActive && in.slotBelowLine {
		var b strings.Builder
		b.WriteString("\r\n")
		if in.hasPrompt && in.promptVT != "" {
			b.WriteString(in.promptVT)
			writeCursorCol(&b, in.promptX)
		}
		t.term.Write([]byte(b.String()))
		in.hasPrompt = false
		in.slotBelowLine = false
	}
	return hadDraft
}

// finishExternalWriteLocked restores a temporarily hidden inline draft after
// external shell output finishes. t.mu is held.
func (t *Terminal) finishExternalWriteLocked(hadDraft bool) {
	in := &t.inline
	if hadDraft && t.term != nil && !t.term.AltScreen() && in.cfg.Active && in.cfg.AcceptInput && len(in.draft) > 0 && !in.slotActive {
		t.renderDraftLocked(false)
	}
}

// adjustInlineAfterResizeLocked keeps slot and draft row anchors aligned after
// a terminal resize/reflow. t.mu is held.
func (t *Terminal) adjustInlineAfterResizeLocked(oldSB vt.Scrollbar) {
	if t.term == nil {
		return
	}
	in := &t.inline
	newSB := t.term.Scrollbar()
	if in.slotActive {
		if in.slotBelowLine {
			_, cy := t.term.Cursor()
			in.slotAbsRow = max(0, int(newSB.Total-newSB.Len)+cy-(in.slotRows-1))
		} else {
			in.slotAbsRow = max(0, in.slotAbsRow+int(newSB.Total)-int(oldSB.Total))
		}
	}
	if in.draftShown {
		_, cy := t.term.Cursor()
		in.draftStartRow = max(0, min(in.draftStartRow+int(newSB.Total)-int(oldSB.Total), int(newSB.Total-newSB.Len)+cy))
	}
}

// snapshotPromptLocked captures the styled VT bytes of the current cursor row
// and the cursor column without disturbing the viewport scroll position.
// t.mu is held.
func (t *Terminal) snapshotPromptLocked() {
	in := &t.inline
	if in.hasPrompt || t.term == nil || t.term.AltScreen() {
		return
	}
	cx, cy := t.term.Cursor()
	sb := t.term.Scrollbar()
	scrolled := !t.term.AtBottom()
	if scrolled {
		t.term.ScrollToBottom()
	}
	vtStr := t.encodeRowVTLocked(cy, cx)
	if scrolled {
		t.term.ScrollToRow(int(sb.Offset))
	}
	in.hasPrompt = true
	in.promptVT = vtStr
	in.promptX = cx
}

// encodeRowVTLocked encodes viewport row y (up to max(lastNonSpace+1, minCols))
// as SGR + UTF-8 text using the terminal's single RenderState t.rs (so no
// second RenderState ever steals libghostty-vt's per-row dirty flags).
// t.mu is held.
func (t *Terminal) encodeRowVTLocked(y, minCols int) string {
	t.rmu.Lock()
	defer t.rmu.Unlock()
	if t.rs == nil {
		text, _ := t.term.RowText(y)
		return strings.TrimRight(string(text), " ")
	}
	if err := t.rs.Update(t.term); err != nil {
		return ""
	}
	// Do not call t.rs.Clean() here: v.paint owns cleaning once rows are built,
	// and dirtyView ensures v.paint rebuilds every visible row from t.rs.
	t.inline.dirtyView = true
	cols, rows := t.rs.Size()
	if y < 0 || y >= rows {
		return ""
	}
	t.rs.Rows()
	var cells []vt.Cell
	for r := 0; r <= y && t.rs.NextRow(); r++ {
		if r == y {
			cells = t.rs.RowCells()
		}
	}
	if len(cells) == 0 {
		return ""
	}
	limit := min(len(cells), cols)
	end := 0
	for x := 0; x < limit; x++ {
		c := cells[x]
		if c.Wide == vt.SpacerTail || c.Wide == vt.SpacerHead {
			continue
		}
		if (c.Codepoint != 0 && c.Codepoint != ' ') || c.HasBackground || c.Style != 0 {
			w := 1
			if c.Wide == vt.WideChar {
				w = 2
			}
			end = x + w
		}
	}
	if minCols > end {
		end = min(minCols, limit)
	}
	if end == 0 {
		return ""
	}
	var b strings.Builder
	var curSGR string
	var gbuf []rune
	for x := 0; x < end; x++ {
		c := cells[x]
		if c.Wide == vt.SpacerTail || c.Wide == vt.SpacerHead {
			continue
		}
		var sgr string
		if c.Style != 0 {
			sgr = t.rs.CellStyle(x).SGR()
		} else if c.HasBackground {
			if c.Palette {
				sgr = fmt.Sprintf("\x1b[48;5;%dm", c.Background.R)
			} else {
				sgr = fmt.Sprintf("\x1b[48;2;%d;%d;%dm", c.Background.R, c.Background.G, c.Background.B)
			}
		}
		if sgr != curSGR {
			b.WriteString("\x1b[0m")
			b.WriteString(sgr)
			curSGR = sgr
		}
		cp := c.Codepoint
		if cp == 0 {
			cp = ' '
		}
		if c.Grapheme && cp != ' ' {
			gbuf = t.rs.CellGraphemes(x, gbuf[:0])
			if len(gbuf) > 0 {
				for _, r := range gbuf {
					b.WriteRune(r)
				}
				continue
			}
		}
		b.WriteRune(cp)
	}
	if curSGR != "" {
		b.WriteString("\x1b[0m")
	}
	return b.String()
}

// eraseDraftLocked clears the currently displayed uncommitted draft and
// restores the saved shell prompt at draftStartRow. t.mu is held.
func (t *Terminal) eraseDraftLocked() {
	in := &t.inline
	if !in.draftShown || t.term == nil {
		in.draftShown = false
		return
	}
	sb := t.term.Scrollbar()
	_, termRows := t.term.Size()
	startY := max(0, min(in.draftStartRow-int(sb.Total-sb.Len), termRows-1))
	var b strings.Builder
	fmt.Fprintf(&b, "\x1b[%d;1H\x1b[J", startY+1)
	if in.hasPrompt && in.promptVT != "" {
		b.WriteString(in.promptVT)
		writeCursorCol(&b, in.promptX)
	}
	t.term.Write([]byte(b.String()))
	in.draftShown = false
	in.hasPrompt = false
}

// renderDraftLocked renders promptVT + draft directly in the terminal grid and
// places the real terminal cursor at draftPos. t.mu is held.
func (t *Terminal) renderDraftLocked(scrollToBottom bool) {
	in := &t.inline
	if t.term == nil || t.term.AltScreen() {
		return
	}
	sb := t.term.Scrollbar()
	wasScrolled := !t.term.AtBottom()
	oldOff := int(sb.Offset)
	if scrollToBottom {
		t.term.ScrollToBottom()
		t.term.SetSelection(nil)
		wasScrolled = false
	}
	if in.draftShown {
		_, termRows := t.term.Size()
		startY := max(0, min(in.draftStartRow-int(sb.Total-sb.Len), termRows-1))
		t.term.Write([]byte(fmt.Sprintf("\x1b[%d;1H\x1b[J", startY+1)))
	} else {
		t.snapshotPromptLocked()
		_, cy := t.term.Cursor()
		sb = t.term.Scrollbar()
		in.draftStartRow = int(sb.Total-sb.Len) + cy
		t.term.Write([]byte("\r\x1b[J"))
	}
	if len(in.draft) == 0 {
		var b strings.Builder
		if in.promptVT != "" {
			b.WriteString(in.promptVT)
			writeCursorCol(&b, in.promptX)
		}
		t.term.Write([]byte(b.String()))
		in.draftShown = false
		in.hasPrompt = false
		if wasScrolled {
			t.term.ScrollToRow(oldOff)
		}
		return
	}
	t.term.Write([]byte(in.promptVT + string(in.draft[:in.draftPos])))
	curX, curY := t.term.Cursor()
	midTotal := t.term.Scrollbar().Total
	if in.draftPos < len(in.draft) {
		t.term.Write([]byte(string(in.draft[in.draftPos:])))
		endTotal := t.term.Scrollbar().Total
		scrolled := int(endTotal - midTotal)
		targetY := max(0, curY-scrolled)
		t.term.Write([]byte(fmt.Sprintf("\x1b[%d;%dH", targetY+1, curX+1)))
	}
	in.draftShown = true
	if wasScrolled {
		t.term.ScrollToRow(oldOff)
	}
}

func normalizeTranscript(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	return strings.ReplaceAll(text, "\n", "\r\n")
}

func writeCursorCol(b *strings.Builder, col int) {
	b.WriteByte('\r')
	if col > 0 {
		fmt.Fprintf(b, "\x1b[%dC", col)
	}
}

// inlineKeyDown handles keyboard input while the terminal is in live inline
// (Agent) mode. Standard copy/select/scroll/zoom/clear bindings still work;
// editing keys update the draft directly in the terminal grid.
func (v *view) inlineKeyDown(ev ui.InputEvent) bool {
	if ev.Key == ui.KeyUnknown {
		return false
	}
	t := v.t
	mods, key := ev.Mods, ev.Key
	if b, ok := t.binding(mods, key); ok {
		switch b.Action {
		case ActionCopy, ActionPaste, ActionSelectAll, ActionClearScreen,
			ActionScrollPageUp, ActionScrollPageDown, ActionScrollToTop, ActionScrollToBottom,
			ActionIncreaseFontSize, ActionDecreaseFontSize, ActionResetFontSize:
			if v.perform(b.Action, b.Performable) || !b.Performable {
				k, _ := vtKey(key)
				v.pending = &pendingKey{key: k, taken: true}
				return true
			}
		}
	}
	if mods&ui.Super != 0 {
		return false
	}
	if key == ui.KeyV && mods == ui.Ctrl && goos == "windows" {
		if v.pasteInline() {
			k, _ := vtKey(key)
			v.pending = &pendingKey{key: k, taken: true}
			return true
		}
	}
	if (key == ui.KeyEscape && mods == 0) || (key == ui.KeyC && mods == ui.Ctrl) {
		var onCancel func()
		cleared := false
		t.mu.Lock()
		if t.inline.cfg.AcceptInput && len(t.inline.draft) > 0 {
			t.inline.draft, t.inline.draftPos = nil, 0
			t.renderDraftLocked(true)
			cleared = true
		} else {
			onCancel = t.inline.cfg.OnCancel
		}
		t.mu.Unlock()
		if cleared {
			v.blinkStart = time.Now()
			v.services.Invalidate()
			return true
		}
		if onCancel != nil {
			onCancel()
		}
		return true
	}
	if !t.inlineAcceptInput() {
		return mods&(ui.Ctrl|ui.Alt) == 0
	}
	switch {
	case key == ui.KeyEnter && mods == 0:
		var submit string
		var onSubmit func(string)
		t.mu.Lock()
		if text := strings.TrimSpace(string(t.inline.draft)); text != "" {
			submit = text
			onSubmit = t.inline.cfg.OnSubmit
			t.inline.draft, t.inline.draftPos = nil, 0
			if t.inline.draftShown {
				t.eraseDraftLocked()
			}
		}
		t.mu.Unlock()
		if submit != "" {
			v.blinkStart = time.Now()
			v.services.Invalidate()
			if onSubmit != nil {
				onSubmit(submit)
			}
		}
		return true
	case key == ui.KeyBackspace:
		v.editInline(func(in *inlineState) bool {
			if in.draftPos == 0 {
				return false
			}
			if mods&(ui.Ctrl|ui.Alt) != 0 {
				i := prevWordStart(in.draft, in.draftPos)
				in.draft = append(in.draft[:i], in.draft[in.draftPos:]...)
				in.draftPos = i
				return true
			}
			in.draft = append(in.draft[:in.draftPos-1], in.draft[in.draftPos:]...)
			in.draftPos--
			return true
		})
		return true
	case key == ui.KeyDelete && mods == 0:
		v.editInline(func(in *inlineState) bool {
			if in.draftPos >= len(in.draft) {
				return false
			}
			in.draft = append(in.draft[:in.draftPos], in.draft[in.draftPos+1:]...)
			return true
		})
		return true
	case key == ui.KeyLeft && mods == 0:
		v.editInline(func(in *inlineState) bool {
			if in.draftPos == 0 {
				return false
			}
			in.draftPos--
			return true
		})
		return true
	case key == ui.KeyRight && mods == 0:
		v.editInline(func(in *inlineState) bool {
			if in.draftPos >= len(in.draft) {
				return false
			}
			in.draftPos++
			return true
		})
		return true
	case (key == ui.KeyHome && mods == 0) || (key == ui.KeyA && mods == ui.Ctrl):
		v.editInline(func(in *inlineState) bool {
			if in.draftPos == 0 {
				return false
			}
			in.draftPos = 0
			return true
		})
		return true
	case (key == ui.KeyEnd && mods == 0) || (key == ui.KeyE && mods == ui.Ctrl):
		v.editInline(func(in *inlineState) bool {
			if in.draftPos == len(in.draft) {
				return false
			}
			in.draftPos = len(in.draft)
			return true
		})
		return true
	case key == ui.KeyU && mods == ui.Ctrl:
		v.editInline(func(in *inlineState) bool {
			if in.draftPos == 0 {
				return false
			}
			in.draft = append(in.draft[:0], in.draft[in.draftPos:]...)
			in.draftPos = 0
			return true
		})
		return true
	case key == ui.KeyK && mods == ui.Ctrl:
		v.editInline(func(in *inlineState) bool {
			if in.draftPos >= len(in.draft) {
				return false
			}
			in.draft = in.draft[:in.draftPos]
			return true
		})
		return true
	case key == ui.KeyW && mods == ui.Ctrl:
		v.editInline(func(in *inlineState) bool {
			if in.draftPos == 0 {
				return false
			}
			i := prevWordStart(in.draft, in.draftPos)
			in.draft = append(in.draft[:i], in.draft[in.draftPos:]...)
			in.draftPos = i
			return true
		})
		return true
	}
	if typesText(key) && (mods&(ui.Ctrl|ui.Alt) == 0 || (goos == "windows" && mods&(ui.Ctrl|ui.Alt) == ui.Ctrl|ui.Alt)) {
		k, unshifted := vtKey(key)
		v.pending = &pendingKey{key: k, unshifted: unshifted, mods: mods, repeat: ev.Repeat}
		return true
	}
	return mods&(ui.Ctrl|ui.Alt) == 0
}

func (v *view) inlineText(text string) bool {
	v.preedit = ""
	p := v.pending
	v.pending = nil
	if p != nil && (p.taken || p.sent) {
		return true
	}
	if !v.t.inlineAcceptInput() || text == "" {
		return true
	}
	v.insertInlineText(text)
	return true
}

func (v *view) inlineCompose(text string, caret int) bool {
	if !v.t.inlineAcceptInput() {
		return true
	}
	t := v.t
	t.mu.Lock()
	if t.term != nil {
		t.term.ScrollToBottom()
		t.term.SetSelection(nil)
	}
	t.mu.Unlock()
	v.preedit, v.preeditCaret, v.pending = text, caret, nil
	v.services.Invalidate()
	return true
}

func (v *view) pasteInline() bool {
	if !v.t.inlineAcceptInput() {
		return false
	}
	text := v.services.ReadClipboard()
	if text == "" {
		return false
	}
	v.insertInlineText(text)
	return true
}

func (v *view) insertInlineText(text string) {
	runes := make([]rune, 0, utf8.RuneCountInString(text))
	for _, r := range text {
		switch {
		case r == '\r' || r == '\n' || r == '\t':
			runes = append(runes, ' ')
		case !unicode.IsControl(r):
			runes = append(runes, r)
		}
	}
	if len(runes) == 0 {
		return
	}
	v.editInline(func(in *inlineState) bool {
		tail := append([]rune(nil), in.draft[in.draftPos:]...)
		in.draft = append(in.draft[:in.draftPos], runes...)
		in.draft = append(in.draft, tail...)
		in.draftPos += len(runes)
		return true
	})
}

func (v *view) editInline(fn func(in *inlineState) bool) {
	t := v.t
	t.mu.Lock()
	changed := false
	if t.term != nil && !t.term.AltScreen() && t.inline.cfg.Active && t.inline.cfg.AcceptInput {
		if fn(&t.inline) {
			t.renderDraftLocked(true)
			changed = true
		}
	}
	t.mu.Unlock()
	if changed {
		v.blinkStart = time.Now()
		v.services.Invalidate()
	}
}

func prevWordStart(runes []rune, pos int) int {
	i := pos
	for i > 0 && unicode.IsSpace(runes[i-1]) {
		i--
	}
	for i > 0 && !unicode.IsSpace(runes[i-1]) {
		i--
	}
	return i
}
