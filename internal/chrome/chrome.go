// Package chrome holds the Turbo-Vision-style visual helpers shared
// by every full-screen TUI component (the main shell in internal/tui,
// and the file manager in internal/filemanager): a drop shadow, a
// "[■]" system-box + icon + title stamped into a window's border, and
// the Unicode glyph set used throughout for menus/icons.
//
// Extracted from internal/tui/chrome.go (2026-11-26) for the same
// reason internal/dialect was extracted from internal/cli that same
// day: internal/filemanager needs this chrome too, but internal/tui
// ALSO needs to import internal/filemanager (to embed it as a page,
// same pattern already used for internal/editor) - internal/
// filemanager importing internal/tui directly would be a cycle.
// internal/tui/chrome.go keeps only what's genuinely tui-specific (the
// desktop background primitive) and re-uses this package for
// everything else.
package chrome

import (
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Unicode glyphs used throughout the TUI to give menus, windows and the
// desktop the look of a 1990s DOS "window manager" toolkit (Borland's
// Turbo Vision, used by Turbo Pascal/C++, and Norton Commander): a system
// box in each window's top-left corner, small icons next to menu entries,
// and a dithered desktop pattern. All of them are single-width glyphs from
// the WGL4/CP437-compatible symbol set so they render correctly in classic
// monospace console fonts.
const (
	IconFile    = "▭" // ▭ WHITE RECTANGLE - a blank sheet of paper.
	IconEdit    = "✎" // ✎ LOWER RIGHT PENCIL - the Editor menu.
	IconFolder  = "▦" // ▦ SQUARE WITH ORTHOGONAL CROSSHATCH FILL - the file manager's own menu entry/directories.
	IconSetup   = "⚙" // ⚙ GEAR.
	IconHelp    = "ℹ" // ℹ INFORMATION SOURCE.
	IconExit    = "✕" // ✕ MULTIPLICATION X.
	IconInstall = "◐" // ◐ CIRCLE WITH LEFT HALF BLACK (a theme/contrast swatch).
	IconAbout   = "★" // ★ BLACK STAR.
	IconAgent   = "◉" // ◉ FISHEYE - the AI agent panel's own menu entry/windows.
	IconWindow  = "■" // ■ BLACK SQUARE, used as the window system/close box.
	IconSwatch  = "■" // ■ BLACK SQUARE, used as a per-theme color swatch.

	// The file manager's own file-category markers (internal/
	// filemanager): a user asked for files of interest to stand out
	// with both a stronger color AND a distinct icon, to make a
	// panel listing scannable at a glance - which file is YOUR
	// source, which is the classic listing, which is ready to run.
	IconSource  = "◆" // ◆ BLACK DIAMOND - BADIG Dignified source (.dmx/.dzx/.dzs), the "real" code.
	IconListing = "≡" // ≡ IDENTICAL TO - a classic ASCII listing (.amx/.azx/.azs).
	IconBinary  = "▣" // ▣ WHITE SQUARE CONTAINING BLACK SMALL SQUARE - a packaged/compiled artifact (.bmx/.p/.tap/.tzx/.dsk).

	// IconMarked flags a file the user tagged (Insert, Norton-Commander
	// style) in internal/filemanager for a batch operation (F2 compiles
	// every tagged file at once instead of just the cursor's).
	IconMarked = "✓" // ✓ CHECK MARK.

	DesktopShade = '▒' // ▒ MEDIUM SHADE - the classic dithered desktop texture.
	BannerRule   = '═' // ═ BOX DRAWINGS DOUBLE HORIZONTAL - a decorative banner rule.
)

// ShadowStyle is the style used to darken the cells a floating window casts
// its drop shadow onto. The rune already on screen is kept (so whatever was
// drawn underneath - desktop texture or another window - still shows its
// shape), only its colors are replaced with black, exactly like Turbo
// Vision's monochrome window shadows.
var ShadowStyle = tcell.StyleDefault.Foreground(tcell.ColorBlack).Background(tcell.ColorBlack)

// DrawShadow paints the classic L-shaped drop shadow cast by a window
// occupying the rectangle (x, y, width, height): two columns along its
// right edge (offset one row down) and one row along its bottom edge
// (offset two columns right). This is the defining visual trait of
// Turbo-Vision-style floating windows.
func DrawShadow(screen tcell.Screen, x, y, width, height int) {
	darken := func(col, row int) {
		mainc, combc, style, _ := screen.GetContent(col, row)
		_, _, attrs := style.Decompose()
		screen.SetContent(col, row, mainc, combc, ShadowStyle.Attributes(attrs))
	}
	for row := y + 1; row <= y+height; row++ {
		darken(x+width, row)
		darken(x+width+1, row)
	}
	for col := x + 2; col < x+width+2; col++ {
		darken(col, y+height)
	}
}

// AttachShadow makes a bordered box cast a drop shadow (see DrawShadow)
// without otherwise changing how it draws its border, background or title.
func AttachShadow(box *tview.Box) {
	box.SetDrawFunc(func(screen tcell.Screen, x, y, width, height int) (int, int, int, int) {
		DrawShadow(screen, x, y, width, height)
		return x + 1, y + 1, width - 2, height - 2
	})
}

// WindowChrome turns a bordered box into a Turbo-Vision-style floating
// window: a "[■]" system/close box glyph and an icon+title label stamped
// into the top border line, plus the drop shadow from AttachShadow. The
// box must already have a border; its own SetTitle is cleared since the
// title is now painted here instead.
//
// CloseBoxGlyph is "[■]": the opening bracket is immediately followed by a
// non-ASCII, non-tag-syntax rune, so tview's "[style]" tag parser treats it
// as plain text (see [tview.Print]) rather than an (invalid) style tag -
// this is safe without needing [tview.Escape]. Exported so tests driving a
// tcell.SimulationScreen can assert a window's chrome actually rendered.
const CloseBoxGlyph = "[" + IconWindow + "]"

func WindowChrome(box *tview.Box, icon, title string, titleColor tcell.Color) {
	box.SetTitle("")
	box.SetDrawFunc(func(screen tcell.Screen, x, y, width, height int) (int, int, int, int) {
		DrawShadow(screen, x, y, width, height)
		if width >= 5 {
			tview.Print(screen, CloseBoxGlyph, x+1, y, 3, tview.AlignLeft, tcell.ColorYellow)
		}
		label := strings.TrimSpace(icon + " " + title)
		if label != "" && width >= 9 {
			tview.Print(screen, " "+label+" ", x+4, y, width-5, tview.AlignLeft, titleColor)
		}
		return x + 1, y + 1, width - 2, height - 2
	})
}

// AttachListScrollbar draws a classic DOS-style scrollbar (▲, a ░ track, a █
// thumb, ▼) along a *tview.List's right edge, visible only once the list
// holds more items than fit on screen - the same glyphs and layout
// internal/editor's own document view already draws for its text content
// (see document_view.go's Draw), reused here so a dialog that might need
// scrolling says so instead of silently relying on the user already knowing
// arrow keys work (reported by the user: the file manager's project list
// gave no hint it could scroll, or that Esc would cancel it).
//
// Call this AFTER WindowChrome (or anything else that calls
// list.Box.SetDrawFunc) - it wraps whatever draw func is already installed
// instead of replacing it, and narrows the inner rect that func returns by
// one column, so the list's own item text is laid out to leave that column
// free rather than drawing under the bar.
//
// The thumb position is only an approximation: tview.List doesn't expose
// its own scroll offset, so this uses GetCurrentItem()/GetItemCount()
// instead - close enough to show roughly where you are, which is all the
// indicator is for.
func AttachListScrollbar(list *tview.List, thumbColor tcell.Color) {
	box := list.Box
	inner := box.GetDrawFunc()
	box.SetDrawFunc(func(screen tcell.Screen, x, y, width, height int) (int, int, int, int) {
		ix, iy, iw, ih := x, y, width, height
		if inner != nil {
			ix, iy, iw, ih = inner(screen, x, y, width, height)
		}
		count := list.GetItemCount()
		if iw <= 1 || ih <= 2 || count <= ih {
			return ix, iy, iw, ih
		}
		current := list.GetCurrentItem()
		track := max(1, ih-2)
		thumb := min(track-1, current*(track-1)/max(1, count-1))
		col := ix + iw - 1
		for dy := 0; dy < ih; dy++ {
			ch := '\u2591'
			style := tcell.StyleDefault
			switch dy {
			case 0:
				ch = '\u2191'
			case ih - 1:
				ch = '\u2193'
			case thumb + 1:
				ch = '\u2588'
				style = style.Foreground(thumbColor)
			}
			screen.SetContent(col, iy+dy, ch, nil, style)
		}
		return ix, iy, iw - 1, ih
	})
}
