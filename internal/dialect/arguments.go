package dialect

import (
	"fmt"
	"os"
	"strings"

	"github.com/wilsonpilon/goBaDig/internal/core"
	"github.com/wilsonpilon/goBaDig/internal/platforms/msx"
)

// ApplyArgumentsRemtag implements the ARGUMENTS remtag
// ("##BB:ARGUMENTS=--initial-line 100 --strip-spaces"): the same flags
// the command line accepts, carried inside the source file, applied on
// top of whatever the caller already resolved (so, like the original,
// they win over the persisted options and over the command line).
// Returns copies - the caller's settings/parser/reports are never
// modified - or the inputs untouched when the file has no ARGUMENTS.
// Nil inputs get defaults only when there is something to apply.
//
// The remaining remtags (EXPORT_FILE, TK_*, EM_*, ...) are applied
// later, by each platform's own CompileFile, since they need that
// platform's knowledge of what they mean.
func ApplyArgumentsRemtag(path string, settings *core.CompileSettings, parser *msx.Parser, reports *core.ReportSettings) (*core.CompileSettings, *msx.Parser, *core.ReportSettings, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		// CompileFile reports a missing/unreadable source with its own
		// (better) message.
		return settings, parser, reports, nil
	}
	arguments := core.ReadRemtagsText(string(data))["ARGUMENTS"]
	if arguments == "" {
		return settings, parser, reports, nil
	}

	args := strings.Fields(arguments)
	overrides, err := ParseCompileOverrides(args)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("remtag arguments: %w", err)
	}
	if rest := StripCompileOverrideFlags(args); len(rest) > 0 {
		return nil, nil, nil, fmt.Errorf("remtag arguments: unsupported argument(s): %s", strings.Join(rest, " "))
	}

	var ownSettings core.CompileSettings
	if settings != nil {
		ownSettings = *settings
	} else {
		ownSettings = *msx.DefaultCompileSettings()
	}
	ownParser := msx.NewParser()
	if parser != nil {
		*ownParser = *parser
	}
	var ownReports core.ReportSettings
	if reports != nil {
		ownReports = *reports
	}
	overrides.ApplyTo(&ownSettings, ownParser, &ownReports)
	return &ownSettings, ownParser, &ownReports, nil
}
