package man

import (
	"fmt"
	"sort"
	"strings"
)

// Bas2RomEntry is one entry of MSXBAS2ROM's own compiler reference
// (resource/msxbas2rom/src/application/reference/
// compiler_reference_catalog.cpp): an MSX-BASIC statement, a function
// or a CMD subcommand as that compiler implements it - which differs
// slightly from the original MSX-BASIC in places, and adds many words
// the original lacks. Generated into bas2rom_data.go by
// tools/genbas2romdict; the text is the compiler author's, in English.
type Bas2RomEntry struct {
	Name       string
	Kind       string // "statement", "function" or "specialCommand"
	Category   string
	Purpose    string
	Syntax     string
	Parameters []string
	Aliases    []string
	Notes      []string
	Support    string // "supported" or "unsupported"
}

// Bas2RomSection is one prose section of the same reference (source
// layout, data types, limitations, ROM formats).
type Bas2RomSection struct {
	ID, Title, Summary, Content string
}

// bas2romTopic is the pseudo-topic ("man bas2rom") for the reference's
// own index; "bas2rom:NAME" (or "bas2rom NAME") opens one word.
const bas2romTopic = "bas2rom"

// normalizeBas2RomName mirrors the compiler's own
// normalizeCompilerReferenceName: trimmed, upper-cased, and a leading
// "CMD " dropped ("CMD WRTVRAM" -> "WRTVRAM").
func normalizeBas2RomName(name string) string {
	upper := strings.ToUpper(strings.TrimSpace(name))
	if rest, ok := strings.CutPrefix(upper, "CMD "); ok && strings.TrimSpace(rest) != "" {
		return strings.TrimSpace(rest)
	}
	return upper
}

// FindBas2RomEntries returns every reference entry for word (matching
// the name or an alias, e.g. "_" for CALL). A word can have several -
// BASE is both an unsupported statement and a supported function.
func FindBas2RomEntries(word string) []Bas2RomEntry {
	key := normalizeBas2RomName(word)
	if key == "" {
		return nil
	}
	var found []Bas2RomEntry
	for _, e := range bas2romEntries {
		match := normalizeBas2RomName(e.Name) == key
		for _, alias := range e.Aliases {
			match = match || normalizeBas2RomName(alias) == key
		}
		if match {
			found = append(found, e)
		}
	}
	return found
}

var bas2romKindLabels = map[string]string{
	"statement":      "statement",
	"function":       "function",
	"specialCommand": "special command (CMD)",
}

// Bas2RomEntriesPage renders entries (all for the same word) as a
// manual page: name and kind, purpose, syntax, parameters, aliases,
// notes - and a prominent line when the compiler does not support it.
func Bas2RomEntriesPage(entries []Bas2RomEntry) Page {
	if len(entries) == 0 {
		return Page{}
	}
	page := Page{Title: "MSXBAS2ROM - " + entries[0].Name}
	text := func(style LineStyle, s string) {
		for line := range strings.SplitSeq(s, "\n") {
			if style == StyleCode {
				page.Lines = append(page.Lines, Line{Text: line, Style: style})
				continue
			}
			for _, wrapped := range wrapText(line, wrapWidth) {
				page.Lines = append(page.Lines, Line{Text: wrapped, Style: style})
			}
		}
	}
	heading := func(style LineStyle, title string) {
		page.TOC = append(page.TOC, TOCEntry{Title: title, Line: len(page.Lines)})
		page.Lines = append(page.Lines, Line{Text: title, Style: style})
	}

	page.Lines = append(page.Lines, Line{Text: page.Title, Style: StyleHeading1})
	for i, e := range entries {
		if len(entries) > 1 {
			heading(StyleHeading2, fmt.Sprintf("%s (%s)", e.Name, bas2romKindLabels[e.Kind]))
		}
		kind := bas2romKindLabels[e.Kind]
		if kind == "" {
			kind = e.Kind
		}
		text(StyleNormal, fmt.Sprintf("%s - %s, %s", e.Name, kind, e.Category))
		if e.Support == "unsupported" {
			text(StyleNormal, "NOT SUPPORTED by MSXBAS2ROM.")
		}
		text(StyleNormal, e.Purpose)
		if e.Syntax != "" {
			heading(StyleHeading3, "SYNTAX")
			text(StyleCode, e.Syntax)
		}
		if len(e.Parameters) > 0 {
			heading(StyleHeading3, "PARAMETERS")
			for _, p := range e.Parameters {
				page.Lines = append(page.Lines, Line{Text: "- " + p, Style: StyleBullet})
			}
		}
		if len(e.Aliases) > 0 {
			heading(StyleHeading3, "ALIASES")
			text(StyleNormal, strings.Join(e.Aliases, ", "))
		}
		if len(e.Notes) > 0 {
			heading(StyleHeading3, "NOTES")
			for _, n := range e.Notes {
				page.Lines = append(page.Lines, Line{Text: "- " + n, Style: StyleBullet})
			}
		}
		if i < len(entries)-1 {
			page.Lines = append(page.Lines, Line{Text: "", Style: StyleNormal})
		}
	}
	page.Lines = append(page.Lines, Line{Text: "", Style: StyleNormal})
	text(StyleNormal, `Source: MSXBAS2ROM's own compiler reference ("man bas2rom" for the whole language reference; "msxbas2rom --doc" prints the compiler's own copy).`)
	return page
}

// bas2romSectionOrder is the order the prose sections appear in the
// "man bas2rom" page; the catalog's own "overview" section only
// explains how to query it through the compiler's MCP server, which is
// of no use here.
var bas2romSectionOrder = []string{"msxBasic", "dataTypes", "limitations", "formats"}

// Bas2RomIndex is the "man bas2rom" page: the reference's prose
// sections, then every statement, function and CMD subcommand grouped
// by kind, each linked through TOC to its own "bas2rom:NAME" page.
func Bas2RomIndex() Page {
	page := Page{Title: "MSXBAS2ROM - language reference"}
	page.Lines = append(page.Lines, Line{Text: page.Title, Style: StyleHeading1})
	page.Lines = append(page.Lines, Line{
		Text:  "Enabled in a .dmx with ##BB:BAS2ROM=true (see the manual's remtags section). The text below is the compiler's own reference.",
		Style: StyleNormal,
	})

	byID := make(map[string]Bas2RomSection, len(bas2romSections))
	for _, s := range bas2romSections {
		byID[s.ID] = s
	}
	for _, id := range bas2romSectionOrder {
		s, ok := byID[id]
		if !ok {
			continue
		}
		page.Lines = append(page.Lines, Line{Text: s.Title, Style: StyleHeading2})
		for _, paragraph := range ParseMarkdown(s.Summary + "\n\n" + s.Content).Lines {
			page.Lines = append(page.Lines, paragraph)
		}
	}

	groups := []struct{ kind, title string }{
		{"statement", "Statements"},
		{"function", "Functions"},
		{"specialCommand", "Special commands (CMD)"},
	}
	for _, g := range groups {
		var names []string
		seen := map[string]bool{}
		for _, e := range bas2romEntries {
			if e.Kind == g.kind && !seen[e.Name] {
				seen[e.Name] = true
				names = append(names, e.Name)
			}
		}
		sort.Strings(names)
		page.Lines = append(page.Lines, Line{Text: fmt.Sprintf("%s (%d)", g.title, len(names)), Style: StyleHeading2})
		for _, name := range names {
			page.TOC = append(page.TOC, TOCEntry{Title: bas2romTopic + ":" + name, Line: len(page.Lines)})
			page.Lines = append(page.Lines, Line{Text: "- " + name, Style: StyleBullet})
		}
	}
	return page
}

// Bas2RomNames lists every distinct word the compiler's reference
// documents (statements, functions and CMD subcommands), sorted.
func Bas2RomNames() []string {
	seen := map[string]bool{}
	var names []string
	for _, e := range bas2romEntries {
		if !seen[e.Name] {
			seen[e.Name] = true
			names = append(names, e.Name)
		}
	}
	sort.Strings(names)
	return names
}

// lookupBas2Rom resolves "bas2rom", "bas2rom:NAME" and "bas2rom NAME".
func lookupBas2Rom(key string) (Page, bool) {
	if key == bas2romTopic {
		return Bas2RomIndex(), true
	}
	for _, prefix := range []string{bas2romTopic + ":", bas2romTopic + " "} {
		if name, ok := strings.CutPrefix(key, prefix); ok {
			if entries := FindBas2RomEntries(name); len(entries) > 0 {
				return Bas2RomEntriesPage(entries), true
			}
		}
	}
	return Page{}, false
}
