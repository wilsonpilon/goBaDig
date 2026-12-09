// AgentPanel is the TUI's AI agent chat window: the user types a
// request, the agent (internal/agent) talks to the configured
// provider (internal/agent/providers/venice, .../claude and
// .../gemini, so far) and may read/list/write files under Root, with
// every write pausing
// for an explicit Approve/Reject (see showWriteConfirm) before
// anything touches the disk.
//
// Built on the same three-point contract as editor.Editor and
// filemanager.FileManager (embeds *tview.Pages, NewAgentPanel(app,
// ..., onClose), Capture for internal/tui's input-routing switch),
// but - unlike those two, which are their own importable packages -
// AgentPanel lives directly in package tui: it has no reason to be
// used from anywhere else, so it reuses this package's own private
// palette type (see paletteFor in tui.go) instead of needing its own
// exported Colors type.
package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"

	"github.com/wilsonpilon/goBaDig/internal/agent"
	"github.com/wilsonpilon/goBaDig/internal/agent/providers/claude"
	"github.com/wilsonpilon/goBaDig/internal/agent/providers/gemini"
	"github.com/wilsonpilon/goBaDig/internal/agent/providers/venice"
	"github.com/wilsonpilon/goBaDig/internal/chrome"
	"github.com/wilsonpilon/goBaDig/internal/config"
)

// providerInfo describes one supported provider's UI-facing bits -
// internal/agent.Provider itself is already provider-agnostic; this
// is just how AgentPanel maps a config.Store provider id to a label,
// a suggested default model, and whether it has a model-listing API
// worth offering a "Buscar Modelos" button for (Venice does; Claude's
// and Gemini's model lineups are short, well-known lists, so they
// aren't worth one). Adding another provider later means adding an
// entry here plus a case in buildAgent, nothing else in this file
// changes.
type providerInfo struct {
	id            string
	label         string
	defaultModel  string
	canListModels bool
}

var supportedProviders = []providerInfo{
	{id: "venice", label: "Venice AI", canListModels: true},
	{id: "claude", label: "Claude", defaultModel: claude.DefaultModel},
	{id: "gemini", label: "Gemini", defaultModel: gemini.DefaultModel},
}

func providerByID(id string) providerInfo {
	for _, p := range supportedProviders {
		if p.id == id {
			return p
		}
	}
	return providerInfo{id: id, label: id}
}

const agentStatusHelp = " Enter Envia   Esc Fecha   Alt+R Raiz   Alt+P Provedor"

// AgentPanel is a full-screen TUI component: a scrollable transcript,
// a one-line input field, and its own dialog overlays (provider
// setup, model picker, root picker, write confirmation) layered on
// top via its embedded *tview.Pages.
type AgentPanel struct {
	*tview.Pages

	app     *tview.Application
	store   *config.Store
	onClose func()
	colors  palette

	root         string
	providerName string
	ag           *agent.Agent

	header     *tview.TextView
	transcript *tview.TextView
	input      *tview.InputField
	status     *tview.TextView

	busy       bool
	dialogOpen bool
}

// NewAgentPanel builds a ready-to-show agent panel rooted at root
// (every list_files/read_file/write_file call the agent makes is
// sandboxed under it - see agent.ToolExecutor). colors is the active
// TUI palette (see paletteFor). onClose is called when the user asks
// to leave the panel (Esc/F10). If a provider was already configured
// in store (Setup/Alt+P from a previous session), it is loaded right
// away; otherwise the panel opens empty and the first message typed
// opens the provider setup form instead of being sent.
func NewAgentPanel(app *tview.Application, store *config.Store, root string, colors palette, onClose func()) *AgentPanel {
	if onClose == nil {
		onClose = func() {}
	}
	p := &AgentPanel{
		Pages:   tview.NewPages(),
		app:     app,
		store:   store,
		onClose: onClose,
		root:    root,
	}

	p.header = tview.NewTextView().SetDynamicColors(true)
	p.transcript = tview.NewTextView().SetDynamicColors(true).SetWrap(true).SetScrollable(true)
	p.transcript.SetText("Peca para a IA listar, ler, criar ou alterar arquivos do projeto. Alt+P configura o provedor.\n")
	p.input = tview.NewInputField().SetLabel("> ")
	p.input.SetDoneFunc(func(key tcell.Key) {
		if key != tcell.KeyEnter {
			return
		}
		text := p.input.GetText()
		if text == "" {
			return
		}
		p.send(text)
	})
	p.status = tview.NewTextView().SetDynamicColors(true)

	layout := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(p.header, 1, 0, false).
		AddItem(p.transcript, 0, 1, false).
		AddItem(p.input, 1, 0, true).
		AddItem(p.status, 1, 0, false)
	p.AddPage("main", layout, true, true)

	p.applyColors(colors)
	p.setHeader()
	p.setStatus(agentStatusHelp)
	p.ensureAgent()
	return p
}

// Input returns the message input field, so internal/tui can give it
// focus when switching to this page - same shape as editor.Editor's
// own Input() method, for the same reason (Pages/Flex's own default
// focus delegation is not reliable enough to lean on here).
func (p *AgentPanel) Input() tview.Primitive { return p.input }

// SetColors restyles an already-built panel - called by internal/tui
// right after the user applies a new theme in Setup > Install, same
// as filemanager.FileManager.SetColors.
func (p *AgentPanel) SetColors(colors palette) {
	p.applyColors(colors)
}

func (p *AgentPanel) applyColors(colors palette) {
	p.colors = colors
	p.header.SetBackgroundColor(colors.menuBg)
	p.header.SetTextColor(colors.menuFg)
	p.transcript.SetBackgroundColor(colors.dialogBg)
	p.transcript.SetTextColor(colors.dialogFg)
	p.input.SetBackgroundColor(colors.dialogBg)
	p.input.SetFieldBackgroundColor(tcell.ColorWhite)
	p.input.SetFieldTextColor(tcell.ColorBlack)
	p.input.SetLabelColor(colors.dialogFg)
	p.status.SetBackgroundColor(tcell.ColorSilver)
	p.status.SetTextColor(tcell.ColorBlack)
}

func (p *AgentPanel) setHeader() {
	p.header.SetText(" Raiz: " + tview.Escape(p.root))
}

func (p *AgentPanel) setStatus(text string) {
	p.status.SetText(tview.Escape(text))
}

func (p *AgentPanel) appendLine(line string) {
	fmt.Fprintln(p.transcript, line)
	p.transcript.ScrollToEnd()
}

// Capture is this component's key-routing hook, called from
// internal/tui's own app.SetInputCapture switch whenever the agent
// page is the front page - same contract as editor.Editor/
// filemanager.FileManager's own Capture. Everything it doesn't
// specifically own (typing, Enter) is returned unchanged, which is
// what lets tview's own focused-widget handling (here, p.input) see
// it right after.
func (p *AgentPanel) Capture(event *tcell.EventKey) *tcell.EventKey {
	if p.dialogOpen {
		return event
	}
	switch event.Key() {
	case tcell.KeyEsc, tcell.KeyF10:
		p.onClose()
		return nil
	}
	if event.Modifiers()&tcell.ModAlt != 0 {
		switch event.Rune() {
		case 'r', 'R':
			p.promptChangeRoot()
			return nil
		case 'p', 'P':
			p.promptPickProvider()
			return nil
		}
	}
	return event
}

// ensureAgent loads whichever provider was last saved as active (see
// config.Store.ActiveAIProvider) and builds p.ag from it. Leaves
// p.ag nil (silently - no error dialog on a freshly-opened panel is
// more useful than an "AI not configured" popup every time) when
// none was ever configured; send() is what notices p.ag == nil and
// opens the setup form instead of trying to talk to a Provider.
func (p *AgentPanel) ensureAgent() {
	name, err := p.store.ActiveAIProvider()
	if err != nil {
		return
	}
	apiKey, model, err := p.store.GetAIProvider(name)
	if err != nil {
		return
	}
	p.buildAgent(name, apiKey, model)
}

func (p *AgentPanel) buildAgent(name, apiKey, model string) {
	var provider agent.Provider
	switch name {
	case "venice":
		provider = venice.New(apiKey, model)
	case "claude":
		provider = claude.New(apiKey, model)
	case "gemini":
		provider = gemini.New(apiKey, model)
	default:
		return
	}
	executor := agent.NewToolExecutor(p.root, p.confirmWrite)
	ag := agent.New(provider, agent.Tools(), executor)
	ag.OnEvent = func(e agent.Event) {
		p.app.QueueUpdateDraw(func() {
			switch e.Kind {
			case agent.EventToolCall:
				p.appendLine(fmt.Sprintf("[gray]> %s %s[-]", e.Call.Name, tview.Escape(truncateOneLine(e.Call.Arguments, 80))))
			case agent.EventToolResult:
				p.appendLine(fmt.Sprintf("[gray]  %s[-]", tview.Escape(truncateOneLine(e.Result, 80))))
			case agent.EventAssistantText:
				if e.Text != "" {
					p.appendLine("[green]IA:[-] " + tview.Escape(e.Text))
				}
			}
		})
	}
	p.ag = ag
	p.providerName = name
}

// truncateOneLine collapses a (possibly multi-line, possibly huge)
// tool argument/result down to a single short line for the
// transcript's compact progress display - the MODEL still gets the
// full, untruncated text via the real tool-result message; this only
// affects what the human sees scroll by.
func truncateOneLine(s string, n int) string {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", " "), "\n", " ")
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// send is called when the user presses Enter in p.input with
// non-empty text. The actual Provider.Send HTTP round trip (and
// every tool call in between) runs on its own goroutine - the first
// use of goroutine+QueueUpdateDraw concurrency in this project, since
// everything else the TUI does (compiling, tokenizing) is fast enough
// to run synchronously on tview's own event-handling goroutine
// without it.
func (p *AgentPanel) send(text string) {
	if p.busy {
		return
	}
	if p.ag == nil {
		p.promptPickProvider()
		return
	}
	p.input.SetText("")
	p.appendLine("[white]Voce:[-] " + tview.Escape(text))
	p.busy = true
	p.setStatus(" Pensando...")
	ag := p.ag
	go func() {
		_, err := ag.UserTurn(context.Background(), text)
		p.app.QueueUpdateDraw(func() {
			p.busy = false
			if err != nil {
				p.appendLine("[red]Erro:[-] " + tview.Escape(err.Error()))
			}
			p.setStatus(agentStatusHelp)
		})
	}()
}

// confirmWrite implements agent.Confirm: called from the agent's own
// background goroutine (never the UI goroutine), it hands control
// back to the UI via QueueUpdateDraw to show the modal, then BLOCKS
// on resultCh until the user picks Approve/Reject - exactly where the
// "every write pauses for confirmation, but reads/lists chain freely"
// rule the user asked for is enforced; agent.Agent itself never knows
// a confirmation even happened.
func (p *AgentPanel) confirmWrite(path string, existed bool, oldContent, newContent string) bool {
	resultCh := make(chan bool, 1)
	p.app.QueueUpdateDraw(func() {
		p.showWriteConfirm(path, existed, oldContent, newContent, resultCh)
	})
	return <-resultCh
}

func (p *AgentPanel) showWriteConfirm(path string, existed bool, oldContent, newContent string, resultCh chan bool) {
	colors := p.colors
	title := "Criar Arquivo"
	if existed {
		title = "Alterar Arquivo"
	}

	var body strings.Builder
	fmt.Fprintf(&body, "Arquivo: %s\n", path)
	if existed {
		body.WriteString("\n--- conteudo atual ---\n")
		body.WriteString(oldContent)
	}
	body.WriteString("\n\n--- conteudo proposto ---\n")
	body.WriteString(newContent)

	view := tview.NewTextView().SetScrollable(true).SetDynamicColors(false)
	view.SetText(body.String())
	view.SetBackgroundColor(colors.dialogBg)
	view.SetTextColor(colors.dialogFg)

	help := tview.NewTextView().SetDynamicColors(true).
		SetText(" [::b]A[::-] Aprovar grava no disco    [::b]R[::-]/Esc Rejeitar ")
	help.SetBackgroundColor(colors.highlight)
	help.SetTextColor(colors.dialogFg)

	respondOnce := false
	respond := func(approved bool) {
		if respondOnce {
			return
		}
		respondOnce = true
		p.closeDialog("agent-confirm")
		resultCh <- approved
	}
	view.SetInputCapture(func(event *tcell.EventKey) *tcell.EventKey {
		switch event.Rune() {
		case 'a', 'A':
			respond(true)
			return nil
		case 'r', 'R':
			respond(false)
			return nil
		}
		if event.Key() == tcell.KeyEsc {
			respond(false)
			return nil
		}
		return event
	})

	box := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(view, 0, 1, true).
		AddItem(help, 1, 0, false)
	box.SetBorder(true).SetBorderColor(colors.border)
	chrome.WindowChrome(box.Box, chrome.IconAgent, title, colors.dialogFg)
	box.SetBackgroundColor(colors.dialogBg)

	window := tview.NewGrid().SetRows(0, 22, 0).SetColumns(0, 76, 0).
		AddItem(box, 1, 1, 1, 1, 0, 0, true)
	window.SetBackgroundColor(colors.desktopBg)

	p.dialogOpen = true
	p.AddPage("agent-confirm", window, true, true)
	p.app.SetFocus(view)
}

func (p *AgentPanel) closeDialog(name string) {
	p.RemovePage(name)
	p.dialogOpen = false
	p.app.SetFocus(p.input)
}

// promptChangeRoot implements Alt+R: pick a new sandbox root for
// every future tool call - rebuilds the agent (and so, deliberately,
// drops the in-memory conversation: v1 does not persist history
// anyway, see OUTLINE.md) so its ToolExecutor points at the new root.
func (p *AgentPanel) promptChangeRoot() {
	colors := p.colors
	form := tview.NewForm()
	form.AddInputField("Raiz do projeto", p.root, 50, nil, nil)
	form.SetBorder(true).SetBorderColor(colors.border)
	chrome.WindowChrome(form.Box, chrome.IconAgent, "Trocar Raiz", colors.dialogFg)
	form.SetBackgroundColor(colors.dialogBg)
	form.SetFieldBackgroundColor(tcell.ColorWhite)
	form.SetFieldTextColor(tcell.ColorBlack)
	form.SetLabelColor(colors.dialogFg)
	form.SetButtonBackgroundColor(colors.highlight)
	form.SetButtonTextColor(colors.desktopFg)
	form.AddButton("Aplicar", func() {
		path := form.GetFormItemByLabel("Raiz do projeto").(*tview.InputField).GetText()
		p.setRoot(path)
		p.closeDialog("agent-root")
	})
	form.AddButton("Cancelar", func() { p.closeDialog("agent-root") })
	form.SetCancelFunc(func() { p.closeDialog("agent-root") })
	form.SetButtonsAlign(tview.AlignRight)

	window := tview.NewGrid().SetRows(0, 7, 0).SetColumns(0, 64, 0).
		AddItem(form, 1, 1, 1, 1, 0, 0, true)
	window.SetBackgroundColor(colors.desktopBg)
	p.dialogOpen = true
	p.AddPage("agent-root", window, true, true)
	p.app.SetFocus(form)
}

func (p *AgentPanel) setRoot(path string) {
	if path == "" {
		return
	}
	p.root = path
	p.setHeader()
	if p.providerName != "" {
		if apiKey, model, err := p.store.GetAIProvider(p.providerName); err == nil {
			p.buildAgent(p.providerName, apiKey, model)
		}
	}
}

// promptPickProvider implements Alt+P (and is also what send() opens
// the first time the user tries to chat with no provider configured
// yet): a short list of the providers AgentPanel knows about -
// picking one opens promptProviderSetup for it. Adding Gemini later
// means adding it to supportedProviders; nothing here changes.
func (p *AgentPanel) promptPickProvider() {
	colors := p.colors
	list := tview.NewList().ShowSecondaryText(false)
	list.SetBorder(true).SetBorderColor(colors.border)
	chrome.WindowChrome(list.Box, chrome.IconAgent, "Escolha o Provedor", colors.dialogFg)
	list.SetBackgroundColor(colors.dialogBg)
	list.SetMainTextStyle(tcell.StyleDefault.Foreground(colors.dialogFg).Background(colors.dialogBg))
	list.SetSelectedBackgroundColor(colors.highlight)
	list.SetSelectedTextColor(colors.desktopFg)
	for _, info := range supportedProviders {
		id := info.id
		list.AddItem(tview.Escape(info.label), "", 0, func() {
			p.closeDialog("agent-pick-provider")
			p.promptProviderSetup(id)
		})
	}
	list.AddItem("Cancelar", "", 0, func() { p.closeDialog("agent-pick-provider") })
	rows := min(len(supportedProviders)+5, 20)
	window := tview.NewGrid().SetRows(0, rows, 0).SetColumns(0, 40, 0).
		AddItem(list, 1, 1, 1, 1, 0, 0, true)
	window.SetBackgroundColor(colors.desktopBg)
	p.dialogOpen = true
	p.AddPage("agent-pick-provider", window, true, true)
	p.app.SetFocus(list)
}

// promptProviderSetup shows the API key + model form for one
// provider, pre-filled from whatever is already stored for it (or
// that provider's suggested default model, if nothing is stored
// yet). "Buscar Modelos" (only offered when the provider has a
// model-listing API worth it - see providerInfo.canListModels) calls
// venice.Provider.ListFunctionModels (network, so it runs on its own
// goroutine too) and opens promptPickModel with the result instead of
// making the user type a model id from memory.
func (p *AgentPanel) promptProviderSetup(providerID string) {
	colors := p.colors
	info := providerByID(providerID)
	apiKey, model, _ := p.store.GetAIProvider(providerID)
	if model == "" {
		model = info.defaultModel
	}
	keyLabel := "Chave de API (" + info.label + ")"

	form := tview.NewForm()
	form.AddInputField(keyLabel, apiKey, 40, nil, nil)
	if field, ok := form.GetFormItemByLabel(keyLabel).(*tview.InputField); ok {
		field.SetMaskCharacter('*')
	}
	form.AddInputField("Modelo", model, 40, nil, nil)
	form.SetBorder(true).SetBorderColor(colors.border)
	chrome.WindowChrome(form.Box, chrome.IconAgent, "Provedor de IA ("+info.label+")", colors.dialogFg)
	form.SetBackgroundColor(colors.dialogBg)
	form.SetFieldBackgroundColor(tcell.ColorWhite)
	form.SetFieldTextColor(tcell.ColorBlack)
	form.SetLabelColor(colors.dialogFg)
	form.SetButtonBackgroundColor(colors.highlight)
	form.SetButtonTextColor(colors.desktopFg)

	if info.canListModels {
		form.AddButton("Buscar Modelos", func() {
			key := form.GetFormItemByLabel(keyLabel).(*tview.InputField).GetText()
			if key == "" {
				p.setStatus(" informe a chave antes de buscar modelos")
				return
			}
			p.setStatus(" buscando modelos...")
			go func() {
				models, err := venice.New(key, "").ListFunctionModels(context.Background())
				p.app.QueueUpdateDraw(func() {
					if err != nil {
						p.setStatus(fmt.Sprintf(" erro ao buscar modelos: %v", err))
						return
					}
					if len(models) == 0 {
						p.setStatus(" nenhum modelo com function calling encontrado")
						return
					}
					p.closeDialog("agent-setup")
					p.promptPickModel(providerID, key, models)
				})
			}()
		})
	}
	form.AddButton("Salvar", func() {
		key := form.GetFormItemByLabel(keyLabel).(*tview.InputField).GetText()
		mdl := form.GetFormItemByLabel("Modelo").(*tview.InputField).GetText()
		p.closeDialog("agent-setup")
		p.saveProvider(providerID, key, mdl)
	})
	form.AddButton("Cancelar", func() { p.closeDialog("agent-setup") })
	form.SetCancelFunc(func() { p.closeDialog("agent-setup") })
	form.SetButtonsAlign(tview.AlignRight)

	window := tview.NewGrid().SetRows(0, 11, 0).SetColumns(0, 64, 0).
		AddItem(form, 1, 1, 1, 1, 0, 0, true)
	window.SetBackgroundColor(colors.desktopBg)
	p.dialogOpen = true
	p.AddPage("agent-setup", window, true, true)
	p.app.SetFocus(form)
}

func (p *AgentPanel) promptPickModel(providerID, apiKey string, models []string) {
	colors := p.colors
	list := tview.NewList().ShowSecondaryText(false)
	list.SetBorder(true).SetBorderColor(colors.border)
	chrome.WindowChrome(list.Box, chrome.IconAgent, "Escolha o Modelo", colors.dialogFg)
	list.SetBackgroundColor(colors.dialogBg)
	list.SetMainTextStyle(tcell.StyleDefault.Foreground(colors.dialogFg).Background(colors.dialogBg))
	list.SetSelectedBackgroundColor(colors.highlight)
	list.SetSelectedTextColor(colors.desktopFg)
	for _, m := range models {
		name := m
		list.AddItem(tview.Escape(name), "", 0, func() {
			p.closeDialog("agent-pick-model")
			p.saveProvider(providerID, apiKey, name)
		})
	}
	list.AddItem("Cancelar", "", 0, func() { p.closeDialog("agent-pick-model") })
	rows := min(len(models)+5, 20)
	window := tview.NewGrid().SetRows(0, rows, 0).SetColumns(0, 50, 0).
		AddItem(list, 1, 1, 1, 1, 0, 0, true)
	window.SetBackgroundColor(colors.desktopBg)
	p.dialogOpen = true
	p.AddPage("agent-pick-model", window, true, true)
	p.app.SetFocus(list)
}

func (p *AgentPanel) saveProvider(providerID, apiKey, model string) {
	if apiKey == "" || model == "" {
		p.setStatus(" chave e modelo sao obrigatorios")
		return
	}
	if err := p.store.SetAIProvider(providerID, apiKey, model); err != nil {
		p.setStatus(fmt.Sprintf(" erro ao salvar provedor: %v", err))
		return
	}
	if err := p.store.SetActiveAIProvider(providerID); err != nil {
		p.setStatus(fmt.Sprintf(" erro ao salvar provedor: %v", err))
		return
	}
	p.buildAgent(providerID, apiKey, model)
	p.setStatus(" provedor " + providerByID(providerID).label + " configurado")
}
