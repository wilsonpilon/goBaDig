package gui

// options_scope.go is the GUI side of the TUI's per-project option
// overrides (internal/tui/tui.go's openOptionsPanel, OUTLINE.md Bloco
// 6): a "Projeto" chooser above the fields switches the panel between
// the global values and a saved project's own - showing that project's
// EFFECTIVE values (its override where it has one, the inherited
// global value otherwise, Store.ResolveOption), writing through
// Store.SetProjectOption, with a "Reverter" button that clears every
// override of the project so it inherits the globals again.
import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/wilsonpilon/goBaDig/internal/config"
	"github.com/wilsonpilon/goBaDig/internal/options"
)

const globalScopeLabel = "Global (todos os projetos)"

// optionScopes lists what the panel's "Projeto" chooser offers: global
// first, then every saved project that applies to category (all of
// them for the shared Basic Dignified category, only same-dialect ones
// otherwise) - labels and the project name behind each ("" = global).
func optionScopes(store *config.Store, category string) (labels, projects []string, err error) {
	saved, err := store.ListProjects()
	if err != nil {
		return nil, nil, err
	}
	labels, projects = []string{globalScopeLabel}, []string{""}
	for _, p := range saved {
		if category != options.CategoryCore && p.Dialect != category {
			continue
		}
		labels = append(labels, p.Name)
		projects = append(projects, p.Name)
	}
	return labels, projects, nil
}

// optionValues is every field's value in scope project ("" = global):
// the global value, or the project's effective one.
func optionValues(store *config.Store, project, category string) (map[string]string, error) {
	if err := store.EnsureOptionDefaults(category, options.Catalog()); err != nil {
		return nil, err
	}
	values := map[string]string{}
	for _, field := range options.ForCategory(category) {
		value, err := store.ResolveOption(project, category, field.Key)
		if err != nil {
			continue // buildOptionsFormItems falls back to the catalog default
		}
		values[field.Key] = value
	}
	return values, nil
}

// applyOptions stores each field's value in scope project; it stops at
// the first one options.Validate rejects, naming the field (the ones
// stored before it keep their new value, like the TUI's Apply).
func applyOptions(store *config.Store, project, category string, fields []options.Field, read []func() string) error {
	for i, field := range fields {
		raw := read[i]()
		var err error
		if project == "" {
			err = store.SetOption(category, field.Key, raw)
		} else {
			err = store.SetProjectOption(project, category, field.Key, raw)
		}
		if err != nil {
			return fmt.Errorf("%s: %w", field.Key, err)
		}
	}
	return nil
}

// revertOptions clears every override of project in category, so it
// inherits the global values again.
func revertOptions(store *config.Store, project, category string, fields []options.Field) error {
	for _, field := range fields {
		if err := store.ClearProjectOption(project, category, field.Key); err != nil {
			return fmt.Errorf("%s: %w", field.Key, err)
		}
	}
	return nil
}

// openOptionsPanel shows the panel for category in scope project.
// Picking another scope in the chooser closes it and reopens on that
// scope; Apply validates the whole form first.
func openOptionsPanel(w fyne.Window, store *config.Store, category, title, project string) {
	values, err := optionValues(store, project, category)
	if err != nil {
		dialog.ShowError(err, w)
		return
	}
	labels, projects, err := optionScopes(store, category)
	if err != nil {
		dialog.ShowError(err, w)
		return
	}
	fields := options.ForCategory(category)
	items, read := buildOptionsFormItems(category, values)
	if category == options.CategoryMSX {
		items = append(items, bas2romDownloadItem(w, fields, items))
	}
	form := widget.NewForm(items...)

	panelTitle := title
	if project != "" {
		panelTitle = title + " - " + project
	}
	var d *dialog.CustomDialog

	var top fyne.CanvasObject = widget.NewLabel("")
	if len(projects) > 1 {
		selected := globalScopeLabel
		for i, p := range projects {
			if p == project {
				selected = labels[i]
			}
		}
		scope := widget.NewSelect(labels, nil)
		scope.SetSelected(selected)
		scope.OnChanged = func(label string) {
			for i, l := range labels {
				if l == label && projects[i] != project {
					d.Hide()
					openOptionsPanel(w, store, category, title, projects[i])
					return
				}
			}
		}
		top = container.NewBorder(nil, nil, widget.NewLabel("Projeto"), nil, scope)
	}

	apply := widget.NewButton("Apply", func() {
		if err := form.Validate(); err != nil {
			dialog.ShowError(err, w)
			return
		}
		if err := applyOptions(store, project, category, fields, read); err != nil {
			dialog.ShowError(err, w)
			return
		}
		d.Hide()
	})
	apply.Importance = widget.HighImportance
	buttons := []fyne.CanvasObject{apply}
	if project != "" {
		buttons = append(buttons, widget.NewButton("Reverter", func() {
			if err := revertOptions(store, project, category, fields); err != nil {
				dialog.ShowError(err, w)
				return
			}
			d.Hide()
			openOptionsPanel(w, store, category, title, project)
		}))
	}
	buttons = append(buttons, widget.NewButton("Cancel", func() { d.Hide() }))

	scroll := container.NewVScroll(form)
	scroll.SetMinSize(fyne.NewSize(480, 360))
	d = dialog.NewCustomWithoutButtons(panelTitle, container.NewBorder(top, nil, nil, nil, scroll), w)
	d.SetButtons(buttons)
	d.Show()
}
