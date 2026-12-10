package edit

// Fyne-side key/shortcut-name translation for the GUI editor view
// (gui_view.go). Deliberately reuses commands()/neKeyCommands'
// existing key-name strings ("Left", "Ctrl-W", "Alt-K", ...) instead
// of a second, separately-maintained binding table - the TUI's own
// keyName/commandForKey (commands.go) already normalize a tcell event
// into exactly these strings; this file does the equivalent
// normalization for Fyne's two, disjoint key-delivery paths (plain
// keys via Focusable.TypedKey, Ctrl/Alt combinations via
// fyne.Shortcutable.TypedShortcut - see gui_view.go's doc comment for
// why Fyne splits them that way) and then looks the result up in the
// SAME table.
import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// fyneKeyBaseNames maps the Fyne key names that read differently from
// their commands.go counterpart (an arrow/Home/End/PgUp.../Backspace/
// Enter/Tab/Insert, all spelled one way in neKeyCommands' keys lists
// and another way as a fyne.KeyName constant) to the canonical
// spelling. Letter and digit keys need no entry: fyne.KeyName for
// those IS already the bare letter ("W", "L", "2", ...), identical to
// what commands.go's keys lists use for Ctrl-W/Alt-K/Ctrl-2/etc.
var fyneKeyBaseNames = map[fyne.KeyName]string{
	fyne.KeyLeft:      "Left",
	fyne.KeyRight:     "Right",
	fyne.KeyUp:        "Up",
	fyne.KeyDown:      "Down",
	fyne.KeyHome:      "Home",
	fyne.KeyEnd:       "End",
	fyne.KeyPageUp:    "PgUp",
	fyne.KeyPageDown:  "PgDn",
	fyne.KeyBackspace: "Backspace",
	fyne.KeyDelete:    "Delete",
	fyne.KeyReturn:    "Enter",
	fyne.KeyEnter:     "Enter",
	fyne.KeyTab:       "Tab",
	fyne.KeyInsert:    "Insert",
	fyne.KeyEscape:    "Escape",
}

func fyneKeyBase(name fyne.KeyName) string {
	if mapped, ok := fyneKeyBaseNames[name]; ok {
		return mapped
	}
	return string(name)
}

// commandForKeyName looks a canonical key-name string (already in the
// "Ctrl-"/"Alt-"/"Shift-"-prefixed form commands.go's own keys lists
// use) up in the shared commands() table - the Fyne-side equivalent of
// commands.go's own commandForKey, which does the same lookup from a
// tcell.EventKey instead.
func commandForKeyName(name string) (commandSpec, bool) {
	for _, command := range commands() {
		for _, binding := range command.keys {
			if binding == name {
				return command, true
			}
		}
	}
	return commandSpec{}, false
}

// fyneCommandForKey resolves a plain (unmodified, or Shift-only) key
// event delivered through Focusable.TypedKey - every neKeyCommands
// binding with no Ctrl/Alt combination (arrows, Home/End, PgUp/PgDn,
// Backspace/Delete, Enter, Insert, Tab). shiftHeld disambiguates Tab
// from Shift-Tab (edit.unindent's "Backtab" binding) - Fyne's
// fyne.KeyEvent carries no modifier bits at all (unlike tcell's
// EventKey), so GUIEditorView tracks Shift up/down itself via
// desktop.Keyable (see gui_view.go) purely to resolve this one
// ambiguity.
func fyneCommandForKey(name fyne.KeyName, shiftHeld bool) (commandSpec, bool) {
	base := fyneKeyBase(name)
	if base == "Tab" && shiftHeld {
		return commandForKeyName("Backtab")
	}
	return commandForKeyName(base)
}

// fyneModifierPrefix renders a fyne.KeyModifier combination in the
// same "Ctrl-Alt-Shift-" order commands.go's keyName (tcell version)
// already produces.
func fyneModifierPrefix(mod fyne.KeyModifier) string {
	prefix := ""
	if mod&fyne.KeyModifierControl != 0 {
		prefix += "Ctrl-"
	}
	if mod&fyne.KeyModifierAlt != 0 {
		prefix += "Alt-"
	}
	if mod&fyne.KeyModifierShift != 0 {
		prefix += "Shift-"
	}
	return prefix
}

// fyneCommandForShortcut resolves a Ctrl/Alt key combination delivered
// through fyne.Shortcutable.TypedShortcut. Most arrive as
// *desktop.CustomShortcut (the catch-all Fyne's desktop driver builds
// for any Ctrl/Alt combination it doesn't recognize as one of its own
// clipboard/undo gestures - see internal/driver/glfw/window.go's
// triggersShortcut, read directly from the Fyne source for this
// research). A handful of single letters Fyne intercepts earlier as
// its OWN named shortcuts, before a *desktop.CustomShortcut would ever
// be built, and have to be matched by type instead of by key name:
// Ctrl-Z (ShortcutUndo in Fyne, "cursor.scroll-down" in Wib), Ctrl-A
// (ShortcutSelectAll in Fyne, "edit.case-left" in Wib), and - since
// Fase 2 wired up search.go - Ctrl-C (ShortcutCopy in Fyne,
// "search.reverse" in Wib; there's no clipboard integration to lose
// here, so the remap costs nothing). Ctrl-V/Ctrl-X (Paste/Cut) stay
// unresolved - Wib's own scheme doesn't bind either one, so pressing
// them is silently swallowed by Fyne's own shortcut dispatch (never
// reaches TypedKey), same as any other key with no bound command.
func fyneCommandForShortcut(shortcut fyne.Shortcut) (commandSpec, bool) {
	switch sc := shortcut.(type) {
	case *desktop.CustomShortcut:
		return commandForKeyName(fyneModifierPrefix(sc.Modifier) + fyneKeyBase(sc.KeyName))
	case *fyne.ShortcutUndo:
		return commandForKeyName("Ctrl-Z")
	case *fyne.ShortcutSelectAll:
		return commandForKeyName("Ctrl-A")
	case *fyne.ShortcutCopy:
		return commandForKeyName("Ctrl-C")
	default:
		return commandSpec{}, false
	}
}
