package edit

// gui_search.go is the GUI side of search.go/brackets.go's *Editor
// methods (findSearchText, continueSearch, goToLine, searchTextInBlock,
// matchingBracket) - reimplemented directly against *document,
// reporting through GUIEditorView.say instead of e.notice/
// e.updateStatus, and through Fyne dialogs instead of tview ones.
// findText/matchingBracket (the pure, text+offset-only functions those
// originals call) are reused unchanged. search.replace is "Replace
// All" rather than WibEdit's per-occurrence confirm loop - see
// gui_view.go's own doc comment.
import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func (v *GUIEditorView) runSearchCommand(id string) {
	v.closeAutocomplete()
	switch id {
	case "search.find":
		v.promptFind()
	case "search.replace":
		v.promptReplace()
	case "search.forward":
		v.continueSearch(false)
	case "search.reverse":
		v.continueSearch(true)
	case "search.line":
		v.promptGoToLine()
	case "search.bracket":
		v.jumpToMatchingBracket()
	case "search.block":
		v.searchTextInBlock()
	case "search.marker":
		if marker, _, ok := v.document.findBlockMarker(); ok {
			v.notify(false)
			v.say(fmt.Sprintf("Busca movida para a marca de bloco %d [search.marker].", marker+1))
		} else {
			v.say("Nenhuma marca de bloco esta definida [search.marker].")
		}
	// search.differences precisa da 2a janela (Fase 5, segunda
	// janela/split) - nao implementado nesta fase.
	}
}

func (v *GUIEditorView) findSearchText(query string, matchCase, backwards bool) bool {
	d := v.document
	d.searchMatch = false
	start, end, found := findText(d.text, query, d.byteOffset(d.cursor), backwards, matchCase)
	if !found {
		v.notify(false)
		v.say("Texto nao encontrado [search.find].")
		return false
	}
	v.lastSearch = searchState{
		text: query, matchCase: matchCase, backwards: backwards,
		valid: true, start: start, end: end,
	}
	cursor := end
	if backwards {
		cursor = start
	}
	d.setCursor(d.positionAtByte(cursor), false)
	d.setSearchMatch(start, end)
	v.notify(false)
	v.say("Texto encontrado [search.find].")
	return true
}

func (v *GUIEditorView) continueSearch(backwards bool) bool {
	if !v.lastSearch.valid {
		v.say("Use Localizar antes de continuar a busca.")
		return false
	}
	d := v.document
	start, end, found := findText(d.text, v.lastSearch.text, d.byteOffset(d.cursor), backwards, v.lastSearch.matchCase)
	if !found {
		direction := "para frente"
		if backwards {
			direction = "para tras"
		}
		v.say("Nenhuma ocorrencia adicional " + direction + ".")
		return false
	}
	v.lastSearch.start, v.lastSearch.end = start, end
	cursor := end
	if backwards {
		cursor = start
	}
	d.setCursor(d.positionAtByte(cursor), false)
	d.setSearchMatch(start, end)
	v.notify(false)
	v.say("Proxima ocorrencia encontrada.")
	return true
}

func (v *GUIEditorView) goToLine(line int) bool {
	d := v.document
	if line < 1 || line > len(d.lines) {
		v.say(fmt.Sprintf("A linha %d esta fora deste documento.", line))
		return false
	}
	d.setCursor(documentPosition{line: line - 1}, false)
	v.notify(false)
	v.say(fmt.Sprintf("Movido para a linha %d [search.line].", line))
	return true
}

func (v *GUIEditorView) searchTextInBlock() bool {
	d := v.document
	start, end, marked := d.markedBlock()
	if !marked {
		v.say("Defina duas marcas de bloco antes de buscar o texto marcado [search.block].")
		return false
	}
	query := d.text[start:end]
	if query == "" {
		v.say("O bloco marcado esta vazio.")
		return false
	}
	matchCase, backwards := false, false
	if v.lastSearch.valid {
		matchCase, backwards = v.lastSearch.matchCase, v.lastSearch.backwards
	}
	if !v.findSearchText(query, matchCase, backwards) {
		v.say("O texto marcado nao foi encontrado a partir do cursor [search.block].")
		return false
	}
	v.say("Texto marcado encontrado [search.block].")
	return true
}

func (v *GUIEditorView) jumpToMatchingBracket() bool {
	d := v.document
	offset := d.byteOffset(d.cursor)
	match, isBracket, found := matchingBracket(d.text, offset)
	if !isBracket {
		v.say("Posicione o cursor em um parenteses, colchete ou chave [search.bracket].")
		return false
	}
	if !found {
		v.say("Nao ha par correspondente [search.bracket].")
		return false
	}
	d.setCursor(d.positionAtByte(match), false)
	d.setSearchMatch(match, match+1)
	v.notify(false)
	v.say("Par correspondente encontrado [search.bracket].")
	return true
}

// replaceAll replaces every occurrence of query with replacement, scanning
// forward from the top of the document, and reports how many it changed -
// WibEdit's own per-occurrence confirm loop (search.replace in editor.go/
// dialog.go) isn't ported here, a deliberate Fase 2 simplification.
func (v *GUIEditorView) replaceAll(query, replacement string, matchCase bool) int {
	if query == "" {
		return 0
	}
	d := v.document
	count, cursor := 0, 0
	for {
		start, end, found := findText(d.text, query, cursor, false, matchCase)
		if !found {
			break
		}
		d.replaceBytes(start, end, replacement)
		cursor = start + len(replacement)
		count++
	}
	if count > 0 {
		v.notify(true)
	}
	return count
}

func (v *GUIEditorView) promptFind() {
	if v.window == nil {
		return
	}
	query := widget.NewEntry()
	if v.lastSearch.valid {
		query.SetText(v.lastSearch.text)
	}
	matchCase := widget.NewCheck("Diferenciar maiusculas/minusculas", nil)
	backwards := widget.NewCheck("Buscar para tras", nil)
	dialog.ShowForm("Localizar", "Buscar", "Cancelar", []*widget.FormItem{
		widget.NewFormItem("Texto", query),
		widget.NewFormItem("", matchCase),
		widget.NewFormItem("", backwards),
	}, func(ok bool) {
		if !ok || query.Text == "" {
			return
		}
		v.findSearchText(query.Text, matchCase.Checked, backwards.Checked)
	}, v.window)
}

func (v *GUIEditorView) promptReplace() {
	if v.window == nil {
		return
	}
	query := widget.NewEntry()
	replacement := widget.NewEntry()
	matchCase := widget.NewCheck("Diferenciar maiusculas/minusculas", nil)
	dialog.ShowForm("Localizar e substituir", "Substituir tudo", "Cancelar", []*widget.FormItem{
		widget.NewFormItem("Localizar", query),
		widget.NewFormItem("Substituir por", replacement),
		widget.NewFormItem("", matchCase),
	}, func(ok bool) {
		if !ok || query.Text == "" {
			return
		}
		count := v.replaceAll(query.Text, replacement.Text, matchCase.Checked)
		v.say(fmt.Sprintf("%d ocorrencia(s) substituida(s) [search.replace].", count))
	}, v.window)
}

func (v *GUIEditorView) promptGoToLine() {
	if v.window == nil {
		return
	}
	entry := widget.NewEntry()
	dialog.ShowForm("Ir para linha", "Ir", "Cancelar", []*widget.FormItem{
		widget.NewFormItem("Numero da linha", entry),
	}, func(ok bool) {
		if !ok {
			return
		}
		line, err := strconv.Atoi(entry.Text)
		if err != nil {
			v.say("Numero de linha invalido.")
			return
		}
		v.goToLine(line)
	}, v.window)
}
