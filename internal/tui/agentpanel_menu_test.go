package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"

	"github.com/wilsonpilon/goBaDig/internal/config"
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
// send() opens the provider picker/setup form instead of silently
// doing nothing (or crashing) when the user types a message with no
// AI provider active. run() opens the real config.Store (same as
// every other simulated-TUI test in this package - see
// startSimulatedTUI), so the active-provider pointer is saved and
// cleared to a sentinel before the test and restored after it,
// instead of assuming this machine's real settings.db has no
// provider configured (a developer may well have set one up for
// manual testing, as happened on the machine this test was written
// on - see docs/releases/v1.68.0.md).
func TestAgentPanelWithNoProviderPromptsSetupOnFirstMessage(t *testing.T) {
	store, err := config.OpenDefault()
	if err != nil {
		t.Fatalf("abrir config.Store: %v", err)
	}
	originalActive, activeErr := store.ActiveAIProvider()
	if err := store.SetActiveAIProvider("nenhum-para-teste"); err != nil {
		t.Fatalf("limpar provedor ativo para o teste: %v", err)
	}
	t.Cleanup(func() {
		if activeErr == nil {
			_ = store.SetActiveAIProvider(originalActive)
		}
	})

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
	if !strings.Contains(contents, "Escolha o Provedor") {
		t.Fatalf("expected the provider picker to open on first message with no provider configured.\nScreen contents:\n%s", contents)
	}

	press(tcell.KeyEnter, 0, tcell.ModNone) // pick the first provider in the list

	contents = dumpScreenText(screen)
	if !strings.Contains(contents, "Provedor de IA") {
		t.Fatalf("expected the provider setup form to open after picking a provider.\nScreen contents:\n%s", contents)
	}

	press(tcell.KeyEscape, 0, tcell.ModNone) // close the setup form (Cancel via SetCancelFunc)
	press(tcell.KeyEscape, 0, tcell.ModNone) // close the agent panel

	stopSimulatedTUI(t, app, errCh)
}
