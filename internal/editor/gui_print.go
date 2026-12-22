package edit

// gui_print.go is the GUI side of print_setup.go/printer.go/
// pdf_export.go's *Editor methods (printSetup, printDocument,
// printBlock, ejectPage, exportPDFTo) - reimplemented directly against
// *document, reporting through GUIEditorView.say and Fyne dialogs
// instead of e.notice and tview ones. The pure document methods those
// originals call (printStreamForText, pdfForText, markedBlock) and the
// platform printer (sendToDefaultPrinter) are reused unchanged, so a
// page comes out byte for byte the same from the TUI and the GUI.
import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

// SetPath tells the view which file it is showing, only so PDF export
// can refuse to overwrite the document itself - the view otherwise has
// no notion of a file (gui_view.go).
func (v *GUIEditorView) SetPath(path string) { v.path = path }

func (v *GUIEditorView) runPrintCommand(id string) {
	v.closeAutocomplete()
	switch id {
	case "print.document":
		v.printText(v.document.text)
	case "print.block":
		start, end, ok := v.document.markedBlock()
		if !ok {
			v.say("Defina duas marcas de bloco antes de imprimir o bloco [print.block].")
			return
		}
		v.printText(v.document.text[start:end])
	case "print.eject":
		v.sendToPrinter([]byte{'\f'}, "Pagina ejetada na impressora padrao [print.eject].")
	case "print.setup":
		v.promptPrintSetup()
	case "print.pdf":
		v.promptExportPDF()
	}
}

func (v *GUIEditorView) printText(text string) {
	stream, err := v.document.printStreamForText(text)
	if err != nil {
		v.say("erro ao imprimir: " + err.Error())
		return
	}
	v.sendToPrinter(stream, fmt.Sprintf("Enviados %d bytes para a impressora padrao.", len(stream)))
}

func (v *GUIEditorView) sendToPrinter(stream []byte, success string) {
	if v.printer == nil {
		v.say("erro ao imprimir: a impressora padrao nao esta disponivel")
		return
	}
	if err := v.printer(stream); err != nil {
		v.say("erro ao imprimir: " + err.Error())
		return
	}
	v.say(success)
}

var formfeedAfterChoices = []string{"Nenhuma", "Uma pagina", "Duas paginas"}

func (v *GUIEditorView) promptPrintSetup() {
	if v.window == nil {
		return
	}
	d := v.document
	top := widget.NewEntry()
	top.SetText(strconv.Itoa(d.printTopMargin))
	left := widget.NewEntry()
	left.SetText(strconv.Itoa(d.printLeftMargin))
	length := widget.NewEntry()
	length.SetText(strconv.Itoa(d.pageLength))
	between := widget.NewCheck("", nil)
	between.SetChecked(d.formfeedBetween)
	after := widget.NewSelect(formfeedAfterChoices, nil)
	after.SetSelectedIndex(d.formfeedAfter)

	dialog.ShowForm("Configurar impressao", "OK", "Cancelar", []*widget.FormItem{
		widget.NewFormItem("Margem superior", top),
		widget.NewFormItem("Margem esquerda", left),
		widget.NewFormItem("Linhas por pagina", length),
		widget.NewFormItem("Quebra de pagina entre paginas", between),
		widget.NewFormItem("Paginas ao final", after),
	}, func(ok bool) {
		if !ok {
			return
		}
		if err := v.applyPrintSetup(top.Text, left.Text, length.Text, between.Checked, after.SelectedIndex()); err != nil {
			v.say("configuracao de impressao invalida: " + err.Error())
			return
		}
		v.say("Configuracao de impressao aplicada [print.setup].")
	}, v.window)
}

// applyPrintSetup validates and stores the print setup, with the same
// limits print_setup.go enforces (margins 0-10000, page length
// 1-10000, 0-2 trailing formfeeds); nothing is stored unless every
// field is valid.
func (v *GUIEditorView) applyPrintSetup(top, left, length string, formfeedBetween bool, formfeedAfter int) error {
	values := make([]int, 3)
	for i, field := range []struct {
		label, text string
		minimum     int
	}{
		{"Margem superior", top, 0},
		{"Margem esquerda", left, 0},
		{"Linhas por pagina", length, 1},
	} {
		n, err := strconv.Atoi(strings.TrimSpace(field.text))
		if err != nil {
			return fmt.Errorf("%s: %w", field.label, err)
		}
		if n < field.minimum || n > 10000 {
			return fmt.Errorf("%s deve estar entre %d e 10000", field.label, field.minimum)
		}
		values[i] = n
	}
	if formfeedAfter < 0 || formfeedAfter > 2 {
		return errors.New("paginas ao final deve ser Nenhuma, Uma pagina ou Duas paginas")
	}
	d := v.document
	d.printTopMargin, d.printLeftMargin, d.pageLength = values[0], values[1], values[2]
	d.formfeedBetween, d.formfeedAfter = formfeedBetween, formfeedAfter
	return nil
}

func (v *GUIEditorView) promptExportPDF() {
	if v.window == nil {
		return
	}
	suggestion := "saida.pdf"
	if v.path != "" {
		suggestion = strings.TrimSuffix(v.path, filepath.Ext(v.path)) + ".pdf"
	}
	entry := widget.NewEntry()
	entry.SetText(suggestion)
	dialog.ShowForm("Exportar PDF", "Exportar", "Cancelar", []*widget.FormItem{
		widget.NewFormItem("Arquivo PDF", entry),
	}, func(ok bool) {
		if ok {
			v.exportPDFTo(strings.TrimSpace(entry.Text), false)
		}
	}, v.window)
}

// exportPDFTo renders the whole document through the same print
// stream the printer gets (pdfForText) and writes it to path - never
// over the document's own file, and, like the TUI, only over another
// existing file after the user confirms.
func (v *GUIEditorView) exportPDFTo(path string, overwrite bool) {
	if path == "" {
		v.say("Informe o arquivo PDF de saida [print.pdf].")
		return
	}
	if sameEditorPath(path, v.path) {
		v.say("O PDF nao pode ser gravado sobre o proprio documento [print.pdf].")
		return
	}
	data, err := v.document.pdfForText(v.document.text)
	if err != nil {
		v.say("erro ao gerar o PDF: " + err.Error())
		return
	}
	if _, statErr := os.Stat(path); statErr == nil && !overwrite {
		if v.window == nil {
			v.say("O arquivo " + path + " ja existe [print.pdf].")
			return
		}
		dialog.ShowConfirm("Substituir arquivo", path+" ja existe. Substituir?", func(ok bool) {
			if ok {
				v.exportPDFTo(path, true)
			}
		}, v.window)
		return
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		v.say("erro ao gravar o PDF: " + err.Error())
		return
	}
	v.say("PDF exportado: " + path)
}
