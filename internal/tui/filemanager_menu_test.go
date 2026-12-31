package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// TestFileMenuOpensAndClosesTheFileManager is the same class of
// regression test as TestEditorMenuOpensAndClosesWibEdit, for
// internal/filemanager's two-panel component wired in as File > File
// Manager (merged into the File menu rather than its own top-level
// "Files" menu, per the user's own request once the file manager
// became the project's de facto control center): opens File > File
// Manager, asserts the file manager's own chrome (its status bar of
// shortcuts) actually renders, then exits it (Escape) and asserts the
// desktop is visible again.
func TestFileMenuOpensAndClosesTheFileManager(t *testing.T) {
	screen := tcell.NewSimulationScreen("")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	screen.SetSize(80, 24)

	appCh := make(chan *tview.Application, 1)
	errCh := make(chan error, 1)
	go func() {
		errCh <- run(screen, func(a *tview.Application) { appCh <- a })
	}()

	var app *tview.Application
	select {
	case app = <-appCh:
	case <-time.After(2 * time.Second):
		t.Fatal("run() never became ready")
	}

	press := func(key tcell.Key, r rune, mod tcell.ModMask) {
		screen.InjectKey(key, r, mod)
		time.Sleep(30 * time.Millisecond)
	}

	// File is already the active menu at startup; open its dropdown
	// and select the first item, "File Manager".
	press(tcell.KeyEnter, 0, tcell.ModNone)
	press(tcell.KeyEnter, 0, tcell.ModNone)

	contents := dumpScreenText(screen)
	if !strings.Contains(contents, "Tab Painel") {
		t.Fatalf("file manager chrome not found on screen after File > File Manager.\nScreen contents:\n%s", contents)
	}

	press(tcell.KeyEscape, 0, tcell.ModNone)

	contents = dumpScreenText(screen)
	if strings.Contains(contents, "Tab Painel") {
		t.Fatalf("file manager chrome still on screen after Escape; it did not close.\nScreen contents:\n%s", contents)
	}
	if !strings.Contains(contents, "goBaDig") {
		t.Fatalf("goBaDig desktop not visible again after closing the file manager.\nScreen contents:\n%s", contents)
	}

	done := make(chan struct{})
	go func() {
		app.Stop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("app.Stop() did not return")
	}

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("run() returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("run() did not return after Stop()")
	}
}

// TestCtrlLForcesAFullRepaintWithoutDisturbingTheCurrentPage covers the fix
// for a user-reported bug (2026-12-31): leftover/stray characters in the
// status bars (both the desktop's and the file manager's) under Windows
// Terminal, which the user confirmed a manual window resize fixed - this
// pointed at tcell's screen buffer going stale relative to the real
// terminal, not at anything wrong with the status text itself (already
// checked separately). Ctrl+L (tview's own Application.Sync, the universal
// terminal "redraw" convention) is the in-app substitute for that manual
// resize. This test can't reproduce the corruption itself (a
// SimulationScreen never goes stale that way), but it does cover the
// regression that actually matters here: Ctrl+L must reach app.Sync() (and
// not, say, fall through to some page's own key handling) from every page,
// the desktop included, without closing or otherwise disturbing whatever
// was open.
func TestCtrlLForcesAFullRepaintWithoutDisturbingTheCurrentPage(t *testing.T) {
	screen := tcell.NewSimulationScreen("")
	if err := screen.Init(); err != nil {
		t.Fatalf("init simulation screen: %v", err)
	}
	screen.SetSize(80, 24)

	appCh := make(chan *tview.Application, 1)
	errCh := make(chan error, 1)
	go func() {
		errCh <- run(screen, func(a *tview.Application) { appCh <- a })
	}()

	var app *tview.Application
	select {
	case app = <-appCh:
	case <-time.After(2 * time.Second):
		t.Fatal("run() never became ready")
	}

	press := func(key tcell.Key, r rune, mod tcell.ModMask) {
		screen.InjectKey(key, r, mod)
		time.Sleep(30 * time.Millisecond)
	}

	// On the desktop: Ctrl+L must not open the File menu or otherwise
	// change what's on screen. A no-op press first (rather than reading
	// the screen immediately) makes sure the very first frame has
	// actually been drawn before "before" is captured - run()'s ready
	// callback fires just before app.Run() starts its own draw loop, so
	// reading the screen right away would race the first paint.
	press(tcell.KeyCtrlL, 0, tcell.ModCtrl)
	before := dumpScreenText(screen)
	press(tcell.KeyCtrlL, 0, tcell.ModCtrl)
	if got := dumpScreenText(screen); got != before {
		t.Fatalf("Ctrl+L changed the desktop screen contents.\nbefore:\n%s\nafter:\n%s", before, got)
	}

	// Open File > File Manager, then Ctrl+L must not close it.
	press(tcell.KeyEnter, 0, tcell.ModNone)
	press(tcell.KeyEnter, 0, tcell.ModNone)
	if !strings.Contains(dumpScreenText(screen), "Tab Painel") {
		t.Fatal("file manager chrome not found after File > File Manager")
	}
	press(tcell.KeyCtrlL, 0, tcell.ModCtrl)
	if !strings.Contains(dumpScreenText(screen), "Tab Painel") {
		t.Fatal("Ctrl+L closed the file manager instead of just forcing a repaint")
	}
	press(tcell.KeyEscape, 0, tcell.ModNone)

	done := make(chan struct{})
	go func() {
		app.Stop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("app.Stop() did not return")
	}
	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("run() returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("run() did not return after Stop()")
	}
}
