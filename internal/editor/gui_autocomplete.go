package edit

// gui_autocomplete.go is the GUI side of autocomplete.go's *Editor
// methods (refreshAutocomplete, closeAutocomplete, confirmAutocomplete)
// - reimplemented directly against *GUIEditorView instead of *Editor,
// reusing autocompleteState and the pure, toolkit-independent helpers
// (wordPrefixBeforeCursor, candidatesFor) completely unchanged. Only
// the popup itself is new: the TUI draws it as a transient overlay
// repainted every frame (drawAutocompletePopup, called from Editor.
// Draw - see that file's own comment on why it isn't a tview.Primitive
// page), which has no equivalent in Fyne's retained-widget model; here
// it is a persistent *widget.PopUp + *widget.List, built once lazily
// and repositioned/refreshed in place on every keystroke instead of
// rebuilt, anchored with PopUp.ShowAtRelativePosition relative to the
// view itself (the same CanvasForObject lookup v.requestFocus already
// uses) rather than an absolute screen position.
import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// maxAutocompleteVisibleRows caps the popup's own height, independent
// of maxAutocompleteCandidates (autocomplete.go) which caps the
// candidate list itself - a tall list still scrolls via widget.List,
// it just doesn't grow the popup past this many rows.
const maxAutocompleteVisibleRows = 8

// refreshAutocomplete re-evaluates the popup against the current
// cursor position - called from notify (gui_view.go) after every edit
// and every cursor movement, mirroring exactly how editor.go's
// bindWindow calls Editor.refreshAutocomplete from both its changed
// and moved callbacks (not from key handling directly), so it reacts
// uniformly to typing, Backspace, the arrow keys, and any other
// command that moves the cursor or changes the text, without each one
// needing its own case.
func (v *GUIEditorView) refreshAutocomplete() {
	if v.dialect == dialectNone {
		v.closeAutocomplete()
		return
	}
	prefix, anchor := wordPrefixBeforeCursor(v.document)
	candidates := candidatesFor(resolveDialect(v.dialect, v.document.text), prefix)
	if len(candidates) == 0 {
		v.closeAutocomplete()
		return
	}
	v.ac = &autocompleteState{anchor: anchor, candidates: candidates}
	v.showAutocompletePopup()
}

func (v *GUIEditorView) closeAutocomplete() {
	if v.ac == nil {
		return
	}
	v.ac = nil
	v.hideAutocompletePopup()
}

// confirmAutocomplete mirrors Editor.confirmAutocomplete exactly: compute
// the byte range being completed, close the popup first (so the refresh
// notify() triggers below sees v.ac == nil and starts clean), then replace
// and notify.
func (v *GUIEditorView) confirmAutocomplete() {
	if v.ac == nil {
		return
	}
	if len(v.ac.candidates) == 0 {
		v.closeAutocomplete()
		return
	}
	choice := v.ac.candidates[v.ac.selected]
	d := v.document
	start := d.byteOffset(d.clamp(v.ac.anchor))
	end := d.byteOffset(d.cursor)
	choice = matchCandidateCase(choice, d.text[start:end])
	v.closeAutocomplete()
	v.notify(d.replace(start, end, choice))
}

// moveAutocompleteSelection mirrors Capture's tcell.KeyUp/KeyDown branches
// in editor.go: wrap the selected index within the candidate list and
// repaint the popup in place (no recompute - navigating never changes
// which candidates are offered, only which one is highlighted).
func (v *GUIEditorView) moveAutocompleteSelection(delta int) {
	if v.ac == nil || len(v.ac.candidates) == 0 {
		return
	}
	v.ac.selected = (v.ac.selected + delta + len(v.ac.candidates)) % len(v.ac.candidates)
	if v.acList != nil {
		v.acList.Refresh()
		v.acList.ScrollTo(v.ac.selected)
	}
}

// ensureAutocompletePopup builds the popup/list widgets the first time
// they're needed and reuses them afterward - cheaper than rebuilding on
// every keystroke, and simpler than diffing: the list's own callbacks
// close over v (not a copy of v.ac), so refreshing it after v.ac changes
// is enough to show the current state. Returns false (without building
// anything) when the view has no canvas yet - every test that constructs
// a bare *GUIEditorView without attaching it to a window, same "no
// window" precedent gui_search.go/gui_block.go's prompt* methods already
// follow for dialogs.
func (v *GUIEditorView) ensureAutocompletePopup() bool {
	if v.acPopup != nil {
		return true
	}
	c := fyne.CurrentApp().Driver().CanvasForObject(v)
	if c == nil {
		return false
	}
	list := widget.NewList(
		func() int {
			if v.ac == nil {
				return 0
			}
			return len(v.ac.candidates)
		},
		func() fyne.CanvasObject {
			bg := canvas.NewRectangle(color.Transparent)
			return container.NewStack(bg, widget.NewLabel(""))
		},
		func(id widget.ListItemID, o fyne.CanvasObject) {
			if v.ac == nil || id < 0 || id >= len(v.ac.candidates) {
				return
			}
			row := o.(*fyne.Container)
			bg := row.Objects[0].(*canvas.Rectangle)
			label := row.Objects[1].(*widget.Label)
			label.SetText(v.ac.candidates[id])
			if id == v.ac.selected {
				bg.FillColor = guiEditorBlockColor
			} else {
				bg.FillColor = color.Transparent
			}
			bg.Refresh()
		},
	)
	list.OnSelected = func(id widget.ListItemID) {
		if v.ac == nil {
			return
		}
		v.ac.selected = id
		v.confirmAutocomplete()
		v.requestFocus()
	}
	v.acList = list
	v.acPopup = widget.NewPopUp(list, c)
	return true
}

// autocompleteAnchorPosition locates the word being completed on
// screen, the same row/column math drawAutocompletePopup (autocomplete.go)
// uses for the TUI - document.wrap is always on in the GUI (gui_view.go),
// so only that branch is needed here. Returns ok=false when the anchor
// has scrolled off the visible viewport, in which case the popup is
// hidden rather than drawn somewhere meaningless.
func (v *GUIEditorView) autocompleteAnchorPosition() (fyne.Position, bool) {
	d := v.document
	anchor := d.clamp(v.ac.anchor)
	row := d.rowAt(anchor)
	if row < d.top || row >= d.top+d.height {
		return fyne.Position{}, false
	}
	column := d.column(anchor) - d.rows[row].from
	if column < 0 || column >= d.width {
		return fyne.Position{}, false
	}
	cell := v.measureCell()
	screenRow := row - d.top
	return fyne.NewPos(float32(column)*cell.Width, float32(screenRow+1)*cell.Height), true
}

// autocompleteSize picks a width wide enough for the longest candidate
// (in the same monospace cell units the grid itself uses) and a height
// capped at maxAutocompleteVisibleRows - a short list gets a short popup,
// a long one scrolls via widget.List rather than growing without bound.
func (v *GUIEditorView) autocompleteSize() fyne.Size {
	cell := v.measureCell()
	maxLen := 0
	for _, candidate := range v.ac.candidates {
		maxLen = max(maxLen, len(candidate))
	}
	pad := v.Theme().Size(theme.SizeNamePadding)
	width := float32(maxLen+2)*cell.Width + pad*2
	visible := min(len(v.ac.candidates), maxAutocompleteVisibleRows)
	height := float32(visible)*(cell.Height+pad*2) + pad*2
	return fyne.NewSize(width, height)
}

func (v *GUIEditorView) showAutocompletePopup() {
	if !v.ensureAutocompletePopup() {
		return
	}
	rel, ok := v.autocompleteAnchorPosition()
	if !ok {
		v.hideAutocompletePopup()
		return
	}
	v.acPopup.Resize(v.autocompleteSize())
	v.acList.Refresh()
	v.acPopup.ShowAtRelativePosition(rel, v)
}

func (v *GUIEditorView) hideAutocompletePopup() {
	if v.acPopup != nil {
		v.acPopup.Hide()
	}
}
