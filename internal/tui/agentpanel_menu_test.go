package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

// TestAgentMenuOpensAndClosesPanel is the same class of regression
// test as TestEditorMenuOpensAndClosesWibEdit: opens File -> Editor ->
// Agent -> Open (the new menu item wired in tui.go), asserts the
// panel's own chrome actually rendered, then closes it with Escape
// and asserts the desktop is visible again.
func TestAgentMenuOpensAndClosesPanel(t *testing.T) {
	screen, app, errCh := startSimulatedTUI(t)

	press := func(key tcell.Key, r rune, mod tcell.ModMask) {
		screen.InjectKey(key, r, mod)
		time.Sleep(30 * time.Millisecond)
	}

	// Navigate File -> Editor -> Agent, open the menu, select "Open".
	press(tcell.KeyRight, 0, tcell.ModNone)
	press(tcell.KeyRight, 0, tcell.ModNone)
	press(tcell.KeyEnter, 0, tcell.ModNone)
	press(tcell.KeyEnter, 0, tcell.ModNone)

	contents := dumpScreenText(screen)
	if !strings.Contains(contents, "Raiz:") {
		t.Fatalf("agent panel chrome not found on screen after Agent > Open.\nScreen contents:\n%s", contents)
	}

	press(tcell.KeyEscape, 0, tcell.ModNone)

	contents = dumpScreenText(screen)
	if strings.Contains(contents, "Raiz:") {
		t.Fatalf("agent panel still on screen after Escape; panel did not close.\nScreen contents:\n%s", contents)
	}
	if !strings.Contains(contents, "goBaDig") {
		t.Fatalf("goBaDig desktop not visible again after closing the agent panel.\nScreen contents:\n%s", contents)
	}

	stopSimulatedTUI(t, app, errCh)
}

// TestAgentPanelWithNoProviderPromptsSetupOnFirstMessage confirms
// send() opens the provider-setup form instead of silently doing
// nothing (or crashing) when the user types a message before any
// provider has ever been configured for this settings.db.
func TestAgentPanelWithNoProviderPromptsSetupOnFirstMessage(t *testing.T) {
	screen, app, errCh := startSimulatedTUI(t)

	press := func(key tcell.Key, r rune, mod tcell.ModMask) {
		screen.InjectKey(key, r, mod)
		time.Sleep(30 * time.Millisecond)
	}
	typeText := func(s string) {
		for _, r := range s {
			screen.InjectKey(tcell.KeyRune, r, tcell.ModNone)
			time.Sleep(5 * time.Millisecond)
		}
	}

	press(tcell.KeyRight, 0, tcell.ModNone)
	press(tcell.KeyRight, 0, tcell.ModNone)
	press(tcell.KeyEnter, 0, tcell.ModNone)
	press(tcell.KeyEnter, 0, tcell.ModNone)

	typeText("oi")
	press(tcell.KeyEnter, 0, tcell.ModNone)

	contents := dumpScreenText(screen)
	if !strings.Contains(contents, "Provedor de IA") {
		t.Fatalf("expected the provider setup dialog to open on first message with no provider configured.\nScreen contents:\n%s", contents)
	}

	press(tcell.KeyEscape, 0, tcell.ModNone) // close the setup form (Cancel via SetCancelFunc)
	press(tcell.KeyEscape, 0, tcell.ModNone) // close the agent panel

	stopSimulatedTUI(t, app, errCh)
}
