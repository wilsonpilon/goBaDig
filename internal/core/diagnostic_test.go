package core

import (
	"errors"
	"fmt"
	"testing"
)

func TestErrorLocationReadsTheDiagnosticThroughWrapping(t *testing.T) {
	source := []Line{{Number: 0, Text: "PROGRAM"}, {Number: 12, Text: "bad line", File: "main.dmx"}}
	diagnostic := Diagnostic{Message: "boom", Pos: &Position{Source: source, Line: 1, Column: 5}}

	var asPointer error = &diagnostic
	for name, err := range map[string]error{
		"value":   fmt.Errorf("compile main.dmx: %w", diagnostic),
		"pointer": fmt.Errorf("compile main.dmx: %w", asPointer),
	} {
		loc, ok := ErrorLocation(err)
		if !ok || loc.File != "main.dmx" || loc.Line != 12 || loc.Column != 5 || loc.Message != "boom" {
			t.Errorf("%s: got %+v, %v", name, loc, ok)
		}
	}
}

func TestErrorLocationIgnoresErrorsWithoutAPosition(t *testing.T) {
	for _, err := range []error{
		nil,
		errors.New("plain"),
		Diagnostic{Message: "no position"},
		Diagnostic{Message: "bad index", Pos: &Position{Source: []Line{{Number: 1}}, Line: 5}},
	} {
		if loc, ok := ErrorLocation(err); ok {
			t.Errorf("ErrorLocation(%v) = %+v, want no location", err, loc)
		}
	}
}
