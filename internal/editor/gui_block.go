package edit

// gui_block.go is the GUI side of block_operations.go's *Editor
// methods (copyBlock, moveBlock, deleteBlock, blockIndent,
// outputBlock) - reimplemented directly against *document, reporting
// through GUIEditorView.say instead of e.notice/e.updateStatus, and
// through Fyne dialogs instead of tview ones. The pure document
// methods those originals already call (markedBlock, blockLineRange,
// indentBlock, unindentBlock, setBlockMarkerAtCursor,
// clearBlockMarkers, findBlockMarker, markCurrentLine,
// markToEndOfLine) are reused unchanged - only the higher-level
// *Editor methods needed a GUI-side twin. See gui_view.go's own doc
// comment for what's deliberately dropped (partial-file/source-run
// bookkeeping, the gutter marker glyphs).
import (
	"fmt"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func (v *GUIEditorView) runBlockCommand(id string) {
	v.closeAutocomplete()
	d := v.document
	switch id {
	case "block.set":
		marker, complete := d.setBlockMarkerAtCursor()
		v.notify(false)
		if complete {
			v.say("Bloco selecionado entre as marcas [block.set].")
		} else {
			v.say(fmt.Sprintf("Marca de bloco %d definida; defina outra marca para selecionar um bloco [block.set].", marker))
		}
	case "block.remove":
		hadMarkers := d.blockMarkerCount > 0
		d.clearBlockMarkers()
		v.notify(false)
		if hadMarkers {
			v.say("Marcas de bloco removidas [block.remove].")
		} else {
			v.say("Nenhuma marca de bloco estava definida [block.remove].")
		}
	case "block.find":
		if marker, _, ok := d.findBlockMarker(); ok {
			v.notify(false)
			v.say(fmt.Sprintf("Movido para a marca de bloco %d [block.find].", marker+1))
		} else {
			v.say("Nenhuma marca de bloco esta definida [block.find].")
		}
	case "block.mark-line":
		d.markCurrentLine()
		v.notify(false)
		v.say("Linha atual marcada [block.mark-line].")
	case "block.mark-end":
		d.markToEndOfLine()
		v.notify(false)
		v.say("Texto ate o fim da linha marcado [block.mark-end].")
	case "block.copy":
		v.copyBlock()
	case "block.move":
		v.moveBlock()
	case "block.delete":
		v.confirmDeleteBlock()
	case "block.delete-direct":
		v.deleteMarkedBlock()
	case "block.indent", "block.unindent":
		v.promptBlockIndent(id)
	case "block.output":
		v.promptBlockOutput()
	}
}

func (v *GUIEditorView) copyBlock() {
	d := v.document
	start, end, ok := d.markedBlock()
	if !ok {
		v.say("Defina duas marcas de bloco antes de copiar [block.copy].")
		return
	}
	if start == end {
		v.say("O bloco marcado esta vazio.")
		return
	}
	destination := d.byteOffset(d.cursor)
	if destination > start && destination < end {
		v.say("O destino da copia esta dentro do bloco marcado.")
		return
	}
	text := d.text[start:end]
	changed := d.replaceBytes(destination, destination, text)
	if destination == end {
		d.setBlockRange(start, end)
	}
	v.notify(changed)
	v.say(fmt.Sprintf("Copiados %d bytes para o cursor.", len(text)))
}

func (v *GUIEditorView) moveBlock() {
	d := v.document
	start, end, ok := d.markedBlock()
	if !ok {
		v.say("Defina duas marcas de bloco antes de mover [block.move].")
		return
	}
	if start == end {
		v.say("O bloco marcado esta vazio.")
		return
	}
	destination := d.byteOffset(d.cursor)
	if destination >= start && destination <= end {
		v.say("O destino da mudanca esta dentro ou na borda do bloco marcado.")
		return
	}
	block := d.text[start:end]
	newDestination := destination
	if destination > end {
		newDestination = destination - len(block)
	}
	d.replaceBytes(start, end, "")
	d.replaceBytes(newDestination, newDestination, block)
	d.setBlockRange(newDestination, newDestination+len(block))
	d.setCursor(d.positionAtByte(newDestination+len(block)), false)
	v.notify(true)
	v.say(fmt.Sprintf("Movidos %d bytes para o cursor.", len(block)))
}

func (v *GUIEditorView) deleteMarkedBlock() {
	d := v.document
	start, end, ok := d.markedBlock()
	if !ok {
		v.say("Defina duas marcas de bloco antes de apagar [block.delete].")
		return
	}
	if start == end {
		v.say("O bloco marcado esta vazio.")
		return
	}
	changed := d.replaceBytes(start, end, "")
	d.clearBlockMarkers()
	v.notify(changed)
	v.say("Bloco marcado apagado.")
}

func (v *GUIEditorView) confirmDeleteBlock() {
	if _, _, ok := v.document.markedBlock(); !ok {
		v.say("Defina duas marcas de bloco antes de apagar [block.delete].")
		return
	}
	if v.window == nil {
		v.deleteMarkedBlock()
		return
	}
	dialog.ShowConfirm("Apagar bloco", "Remover o texto marcado deste documento?", func(ok bool) {
		if ok {
			v.deleteMarkedBlock()
		}
	}, v.window)
}

func (v *GUIEditorView) promptBlockIndent(id string) {
	if _, _, ok := v.document.markedBlock(); !ok {
		v.say("Defina duas marcas de bloco antes de indentar [" + id + "].")
		return
	}
	if v.window == nil {
		return
	}
	label := "Indentar bloco"
	if id == "block.unindent" {
		label = "Remover indentacao do bloco"
	}
	entry := widget.NewEntry()
	entry.SetText("1")
	dialog.ShowForm(label, "OK", "Cancelar", []*widget.FormItem{
		widget.NewFormItem("Espacos/colunas", entry),
	}, func(ok bool) {
		if !ok {
			return
		}
		amount, err := strconv.Atoi(entry.Text)
		if err != nil || amount <= 0 {
			v.say("Quantidade de indentacao invalida.")
			return
		}
		v.applyBlockIndent(id, amount)
	}, v.window)
}

func (v *GUIEditorView) applyBlockIndent(id string, amount int) {
	d := v.document
	start, end, ok := d.markedBlock()
	if !ok || start == end {
		v.say("O bloco marcado esta vazio.")
		return
	}
	var changed bool
	if id == "block.indent" {
		changed = d.indentBlock(amount)
	} else {
		changed = d.unindentBlock(amount)
	}
	v.notify(changed)
	if changed {
		v.say("Indentacao aplicada as linhas marcadas.")
	} else {
		v.say("As linhas marcadas nao precisam dessa mudanca de indentacao.")
	}
}

func (v *GUIEditorView) promptBlockOutput() {
	start, end, ok := v.document.markedBlock()
	if !ok || start == end {
		v.say("Defina duas marcas de bloco antes de exportar [block.output].")
		return
	}
	if v.window == nil {
		return
	}
	text := v.document.text[start:end]
	save := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
		if err != nil {
			v.say("erro ao exportar bloco: " + err.Error())
			return
		}
		if writer == nil {
			return
		}
		defer writer.Close()
		if _, werr := writer.Write([]byte(text)); werr != nil {
			v.say("erro ao exportar bloco: " + werr.Error())
			return
		}
		v.say("Bloco exportado.")
	}, v.window)
	save.Show()
}
