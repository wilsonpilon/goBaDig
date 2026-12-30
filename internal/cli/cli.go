// Package cli implements the command-line surface: flag parsing, the
// --help/--man text, and dispatch into the interactive modes (TUI/GUI).
//
// Design note: the CLI, TUI and GUI are meant to expose, as far as
// possible, the same set of options (see OUTLINE.md, section "Paridade
// de opções entre interfaces"). This stub only has --help/--man/--tui/
// --gui; real conversion flags arrive together with the core engine.
package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/wilsonpilon/goBaDig/internal/about"
	"github.com/wilsonpilon/goBaDig/internal/config"
	"github.com/wilsonpilon/goBaDig/internal/core"
	"github.com/wilsonpilon/goBaDig/internal/dialect"
	"github.com/wilsonpilon/goBaDig/internal/man"
	"github.com/wilsonpilon/goBaDig/internal/platforms/msx"
	"github.com/wilsonpilon/goBaDig/internal/platforms/zx81"
	"github.com/wilsonpilon/goBaDig/internal/platforms/zxspectrum"
	"github.com/wilsonpilon/goBaDig/internal/version"
)

// reportError prints a failure to stderr for the direct CLI path
// (goBaDig <arquivo>, not the --cli console). When err carries a
// source position (a compile Diagnostic), it is preceded by one
// "arquivo:linha:coluna: error: mensagem" line - the single-line,
// no-context format editor tooling (VSCode's problemMatcher, see
// editors/vscode) expects to jump to the right place; the existing
// "goBaDig: " line with the source excerpt and "^" pointer still
// follows, unchanged, for a human reading the terminal directly.
func reportError(err error) {
	if loc, ok := core.ErrorLocation(err); ok {
		fmt.Fprintf(os.Stderr, "%s:%d:%d: error: %s\n", loc.File, loc.Line, loc.Column, loc.Message)
	}
	fmt.Fprintf(os.Stderr, "goBaDig: %v\n", err)
}

// Mode is what the CLI decided to do after looking at the arguments.
type Mode int

const (
	ModeBanner Mode = iota
	ModeHelp
	ModeMan
	ModeVersion
	ModeTUI
	ModeGUI
	ModeConsole
	ModeIncFile
	ModeInstallBas2Rom
)

// Parse reads args (normally os.Args[1:]) and decides which mode to
// run. It never exits the process itself, so it stays easy to test.
func Parse(args []string) Mode {
	if len(args) == 0 {
		return ModeBanner
	}
	for _, a := range args {
		switch a {
		case "-h", "-help", "--help":
			return ModeHelp
		case "-man", "--man":
			return ModeMan
		case "-version", "--version":
			return ModeVersion
		case "-tui", "--tui":
			return ModeTUI
		case "-gui", "--gui":
			return ModeGUI
		case "-cli", "--cli":
			return ModeConsole
		case "-incfile", "--incfile":
			return ModeIncFile
		case "-install-bas2rom", "--install-bas2rom":
			return ModeInstallBas2Rom
		}
	}
	// Unknown flag: stub behaviour is to show help rather than fail
	// silently, since there is no real option set to validate against yet.
	return ModeHelp
}

// HelpText is the --help output.
func HelpText() string {
	return fmt.Sprintf(`goBaDig v%s - Basic Dignified Suite preprocessor (MSX, ZX81, ZX Spectrum)

USO:
    goBaDig [opcao]
    goBaDig <arquivo.dmx|arquivo.dzx|arquivo.dzs>
    goBaDig --execute <arquivo.dmx|arquivo.dzx|arquivo.dzs>
    goBaDig --execute --emulator <nome> <arquivo.dmx|arquivo.dzx|arquivo.dzs>

OPCOES (stub - o conjunto completo ainda esta em planejamento, ver OUTLINE.md):
    --help         mostra esta ajuda e sai
    --version      mostra a versao (bloco/feature) e sai
    --man [topico] mostra a pagina de referencia (estilo "man"); sem
                   topico, lista os disponiveis (comandos do goBaDig
                   e, nas fases seguintes, dicionario de BASIC MSX e
                   manual do ASMSX)
    --tui          abre a interface de terminal (TUI)
    --gui          abre a interface grafica (GUI)
    --cli          abre o modo console: um prompt interativo que fica
                   aguardando comandos, como "theme dracula",
                   "set INITIAL_LINE 10", "settings", "compile
                   programa.dmx", "execute programa.dzx" e "help"
    --execute      compila e abre num emulador real, pronto pra
                   testar: MSX gera um disco .dsk de teste (o
                   programa compilado como AUTOEXEC.BAS) e abre no
                   openMSX; ZX81 gera o .p direto e abre no EightyOne;
                   ZX Spectrum gera o .tap direto e abre no EightyOne
                   tambem (os emuladores precisam estar no PATH)
    --emulator     escolhe outro emulador pro --execute, em vez do
                   padrao de cada plataforma: MSX aceita "openmsx"
                   (padrao), "fmsx" ou "bluemsx+"; ZX81 e ZX Spectrum
                   aceitam "eightyone" (padrao) ou "zesarux"
    --incfile <arquivo.asm>
                   gera <arquivo.inc> a partir do .bin ja compilado
                   (bytes crus em "defb", sem o cabecalho MSX-BASIC
                   se houver) - pronto pra outro .asm incluir via
                   ".INCLUDE"; exige que arquivo.asm ja tenha sido
                   compilado com o asmsx antes
    --install-bas2rom
                   baixa o MSXBAS2ROM (versao oficial mais recente,
                   do GitHub) para bin/ ao lado do goBaDig; usado
                   pelos programas .dmx com a remtag
                   "##BB:BAS2ROM=true", que viram uma ROM em vez de
                   um .bmx tokenizado (o caminho tambem pode ser
                   configurado na opcao BAS2ROM_PATH)

As opcoes abaixo sobrescrevem, so pra esta chamada (sem persistir),
os valores ja configurados via "set"/painel de configuracao
("SETTINGS" lista os valores atuais):
    --initial-line <n>     primeira linha numerada da listagem gerada
    --line-increment <n>   passo entre linhas numeradas
    --tab-size <n>          colunas por TAB ao carregar o .dmx/.dzx/.dzs
    --rem-header / --no-rem-header
                            liga/desliga o cabecalho REM de 2 linhas
    --translate-unicode     traduz Unicode pro equivalente MSX (so MSX)
    --convert-print <?|print>
                            converte PRINT<->? na saida (so MSX)
    --strip-then-goto <t|g> remove um THEN ou GOTO adjacente redundante
                            (so MSX)
    --strip-spaces          remove todo espaco opcional da listagem gerada
    --capitalize-all        capitaliza toda palavra reservada na saida
    --variable-report       grava/imprime o relatorio de substituicao
                            de nome de variavel
    --line-report           grava/imprime o relatorio de correspondencia
                            entre linha Dignified e linha Classic
    --print-reports-to-console
                            imprime os relatorios no console em vez
                            de gravar em arquivo
    --lexer-report          grava/imprime a saida bruta do lexer
    --parser-report         grava/imprime a saida bruta do parser
    --label-report          anota cada linha gerada com o label ou
                            funcao que ela declara/referencia
    --verbose-level <n>     nivel de detalhe das mensagens de
                            conversao, 0 (silencioso) a 5 (detalhado)

Passar um arquivo Dignified (<arquivo.dmx> pro MSX, <arquivo.dzx> pro
ZX81, <arquivo.dzs> pro ZX Spectrum) direto, sem nenhuma opcao,
converte ele: gera a listagem Classic numerada
(<arquivo.amx>/<arquivo.azx>/<arquivo.azs>) e o binario tokenizado
(<arquivo.bmx>/<arquivo.p>/<arquivo.tap>), no mesmo diretorio do
arquivo de entrada.

Sem opcoes, mostra um banner curto (nao entra no modo console).

As tres interfaces (CLI, TUI, GUI) expoem, na medida do possivel, o
mesmo conjunto de opcoes - ver OUTLINE.md, secao "Paridade de opcoes
entre interfaces".
`, version.Version)
}

// VersionText is the --version output - same wording as the console's
// own "version" command (ver console.go), so both report identically.
func VersionText() string {
	return fmt.Sprintf("goBaDig v%s (bloco %s, feature %s)",
		version.Version, version.Block, version.Feature)
}

// Banner is the short message printed when goBaDig runs with no flags.
func Banner() string {
	return fmt.Sprintf("goBaDig v%s (bloco %s, feature %s) - use --help para as opcoes.\n",
		version.Version, version.Block, version.Feature)
}

// Run handles the non-interactive modes (help/man/banner/compile/
// execute), printing to stdout and reporting the exit code. It
// returns handled=false when the caller (main) still needs to
// launch an interactive mode (TUI/GUI).
func Run(args []string) (handled bool, exitCode int) {
	// "--emulator <name>" is read from the ORIGINAL args (it must be,
	// since stripEmulatorFlag below removes it) and then stripped out
	// of the slice every OTHER piece of parsing sees from here on -
	// otherwise "goBaDig --execute --emulator zesarux prog.dzs" would
	// have executeFileArg (below) mistake "--emulator"'s own VALUE
	// ("zesarux") for the file to execute, since that flag can appear
	// on either side of --execute's own filename (ver emulatorArg's
	// own doc comment).
	emulator := emulatorArg(args)
	args = stripEmulatorFlag(args)

	// Same shape as --emulator just above: read the one-shot compile
	// overrides from the ORIGINAL args, then strip their flags+values
	// out before anything else (compileFileArg, Parse) scans args for
	// a bare positional file - otherwise "goBaDig --initial-line 100
	// prog.dmx" would see "100" as a second file candidate.
	overrides, err := dialect.ParseCompileOverrides(args)
	if err != nil {
		reportError(err)
		return true, 1
	}
	args = dialect.StripCompileOverrideFlags(args)

	// --execute is checked before Parse even runs: unlike a bare
	// positional file (compileFileArg, below, matched only once
	// Parse has found no other flag), --execute needs its own
	// explicit flag plus the filename right after it, which Parse's
	// own single-token flag matching has no way to carry.
	if path, ok := executeFileArg(args); ok {
		return true, runExecute(path, emulator)
	}
	switch Parse(args) {
	case ModeHelp:
		// A bare positional file ("goBaDig programa.dmx") falls into
		// this same bucket - Parse has no flag to match it against,
		// mirroring the original engine's own CLI convention
		// (`badig.py <input> [output]`, no verb needed) instead of
		// requiring a "compile" subcommand. An explicit mode flag
		// (--tui, etc.) always takes precedence: Parse already
		// returns that other Mode first, so this is never reached
		// when one is present.
		if path, ok := compileFileArg(args); ok {
			return true, runCompile(path, overrides)
		}
		fmt.Fprint(os.Stdout, HelpText())
		return true, 0
	case ModeMan:
		return true, runMan(manTopicArg(args))
	case ModeVersion:
		fmt.Fprintln(os.Stdout, VersionText())
		return true, 0
	case ModeIncFile:
		return true, runIncFile(incFileArg(args))
	case ModeInstallBas2Rom:
		return true, runInstallBas2Rom()
	case ModeBanner:
		fmt.Fprint(os.Stdout, Banner())
		return true, 0
	default:
		return false, 0
	}
}

// compileFileArg reports the single positional (non-flag) argument in
// args, if there is exactly one - the candidate source file for
// runCompile. Zero or more than one such argument means there is no
// unambiguous single file to compile, so the caller falls back to
// HelpText instead of guessing.
func compileFileArg(args []string) (string, bool) {
	var found string
	count := 0
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			continue
		}
		found = a
		count++
	}
	if count != 1 {
		return "", false
	}
	return found, true
}

// runCompile implements `goBaDig <arquivo.dmx>`/`goBaDig
// <arquivo.dzx>`/`goBaDig <arquivo.dzs>`: the first real "do something
// to a user's file" command in the project (every piece it calls -
// msx.CompileFile/zx81.CompileFile/zxspectrum.CompileFile, each
// wrapping its own core.Run/Tokenize - already existed and was
// validated on its own; this is just the CLI entry point to it,
// dispatching by extension - ver internal/dialect. `goBaDig
// <arquivo.asm>` is the same entry point for ASMSX (Fase 4 of the
// autocomplete+man/help+ASMSX plan, ver OUTLINE.md) - not part of
// dialect.CompileByExtension's own switch, since ASMSX is an
// MSX-specific tool, not a Dignified dialect. overrides (OUTLINE.md,
// Bloco 5, Fase 1) apply on top of whatever the persisted options
// store already has, for this one call only - never written back.
func runCompile(path string, overrides dialect.CompileOverrides) int {
	if strings.EqualFold(filepath.Ext(path), ".asm") {
		return runCompileAsm(path)
	}
	if strings.EqualFold(filepath.Ext(path), ".azs") {
		return runDignifyZxSpectrum(path)
	}
	if strings.EqualFold(filepath.Ext(path), ".azx") {
		return runDignifyZx81(path)
	}
	if strings.EqualFold(filepath.Ext(path), ".amx") {
		return runDignifyMsx(path)
	}
	store, err := config.OpenDefault()
	if err != nil {
		reportError(err)
		return 1
	}
	defer store.Close()

	project, err := store.ProjectForPath(path)
	if err != nil {
		reportError(err)
		return 1
	}
	settings, msxParser, reports, err := dialect.ResolveCompileInputs(store, project)
	if err != nil {
		reportError(err)
		return 1
	}
	overrides.ApplyTo(settings, msxParser, reports)

	classicPath, binaryPath, err := dialect.CompileByExtension(path, settings, msxParser, reports)
	if help, ok := remtagHelpText(err); ok {
		fmt.Fprintln(os.Stdout, help)
		return 0
	}
	if err != nil {
		reportError(err)
		return 1
	}
	fmt.Fprint(os.Stdout, convertedText(path, classicPath, binaryPath))
	return 0
}

// remtagHelpText unwraps "##BB:HELP=true" - the original prints the
// remtag list and exits successfully, so it is not a failure.
func remtagHelpText(err error) (string, bool) {
	var help *core.RemtagHelpError
	if errors.As(err, &help) {
		return help.Text, true
	}
	return "", false
}

// convertedText is the "Convertido: ..." report; the binary line is
// omitted when nothing was tokenized (TK_TOKENIZE=false).
func convertedText(path, classicPath, binaryPath string) string {
	text := fmt.Sprintf("Convertido: %s\n  -> %s\n", path, classicPath)
	if binaryPath != "" {
		text += fmt.Sprintf("  -> %s\n", binaryPath)
	}
	return text
}

// runDignifyZxSpectrum implements `goBaDig <arquivo.azs>`: the
// reverse direction of runCompile for ZX Spectrum - a numbered
// Classic listing going BACK to Dignified source, via
// zxspectrum.DignifyFile (ver internal/platforms/zxspectrum/
// dignify.go). No persisted settings apply here (unlike
// dialect.CompileByExtension's own dialects), so this needs no store/
// project lookup at all, same as runCompileAsm just above.
func runDignifyZxSpectrum(path string) int {
	dzsPath, err := zxspectrum.DignifyFile(path)
	if err != nil {
		reportError(err)
		return 1
	}
	fmt.Fprintf(os.Stdout, "Convertido: %s\n  -> %s\n", path, dzsPath)
	return 0
}

// runDignifyZx81 implements `goBaDig <arquivo.azx>`: the reverse
// direction of runCompile for ZX81 - a numbered Classic listing going
// BACK to Dignified source, via zx81.DignifyFile (ver internal/
// platforms/zx81/dignify.go). Same reasoning as
// runDignifyZxSpectrum just above: no persisted settings apply here,
// so no store/project lookup at all.
func runDignifyZx81(path string) int {
	dzxPath, err := zx81.DignifyFile(path)
	if err != nil {
		reportError(err)
		return 1
	}
	fmt.Fprintf(os.Stdout, "Convertido: %s\n  -> %s\n", path, dzxPath)
	return 0
}

// runDignifyMsx implements `goBaDig <arquivo.amx>`: the reverse
// direction of runCompile for MSX - a numbered Classic listing going
// BACK to Dignified source, via msx.DignifyFile (ver internal/
// platforms/msx/dignify.go). Same reasoning as runDignifyZxSpectrum/
// runDignifyZx81 above: no persisted settings apply here, so no
// store/project lookup at all.
func runDignifyMsx(path string) int {
	dmxPath, err := msx.DignifyFile(path)
	if err != nil {
		reportError(err)
		return 1
	}
	fmt.Fprintf(os.Stdout, "Convertido: %s\n  -> %s\n", path, dmxPath)
	return 0
}

// runCompileAsm resolves the asMSX executable (opening the settings
// store so a configured ASMSX_PATH is honored, same as the console's
// own executeCompileAsm) and compiles path with it.
func runCompileAsm(path string) int {
	store, err := config.OpenDefault()
	if err != nil {
		reportError(err)
		return 1
	}
	defer store.Close()

	asmsxExe, err := msx.ResolveAsmsxPath(store)
	if err != nil {
		reportError(err)
		return 1
	}
	binPath, output, err := msx.CompileAsm(path, asmsxExe)
	if err != nil {
		reportError(err)
		return 1
	}
	if output != "" {
		fmt.Fprintln(os.Stdout, output)
	}
	fmt.Fprintf(os.Stdout, "Compilado: %s\n  -> %s\n", path, binPath)
	return 0
}

// manTopicArg finds the topic name right after a "-man"/"--man" flag,
// anywhere in args ("" if absent or if the flag is the last token) -
// same shape as emulatorArg (below), an independent optional modifier
// rather than a required argument.
func manTopicArg(args []string) string {
	for i, a := range args {
		if a == "-man" || a == "--man" {
			if i+1 < len(args) {
				return args[i+1]
			}
			return ""
		}
	}
	return ""
}

// runMan implements "--man [tópico]": with no topic, prints the
// project's "about"-plus-index page (about.Man(), which itself lists
// every topic via man.Index()); with one, looks it up in internal/man
// and prints its plain-text rendering.
func runMan(topic string) int {
	if topic == "" {
		fmt.Fprintln(os.Stdout, about.Man())
		return 0
	}
	page, err := man.Lookup(topic)
	if err != nil {
		reportError(err)
		return 1
	}
	for _, line := range page.PlainLines() {
		fmt.Fprintln(os.Stdout, line)
	}
	return 0
}

// incFileArg finds the filename argument right after an
// "--incfile"/"-incfile" flag, if present - same shape as
// executeFileArg just below, except incFileArg's flag always sits
// immediately before its own filename (no "--emulator"-style second
// flag can land in between, the way it can for --execute).
func incFileArg(args []string) string {
	for i, a := range args {
		if a == "-incfile" || a == "--incfile" {
			if i+1 < len(args) {
				return args[i+1]
			}
			return ""
		}
	}
	return ""
}

// runIncFile implements "--incfile <arquivo.asm>": the third of the
// asMSX bridge's 3 historical formats (ver OUTLINE.md, Fase 6), the
// one with nothing to do with BASIC at all - it reads the .asm's
// already-compiled .bin and writes a sibling .inc with its bytes as
// asMSX "defb" lines, ready for a DIFFERENT .asm to pull in via its
// own ".INCLUDE "arquivo.inc"".
func runIncFile(path string) int {
	if path == "" {
		fmt.Fprintln(os.Stderr, "goBaDig: uso: --incfile <arquivo.asm>")
		return 1
	}
	incPath, err := msx.BuildIncFile(path)
	if err != nil {
		reportError(err)
		return 1
	}
	fmt.Fprintf(os.Stdout, "Gerado: %s\n  -> %s\n", path, incPath)
	return 0
}

// runInstallBas2Rom implements `goBaDig --install-bas2rom`: downloads
// the latest official MSXBAS2ROM release into bin/ next to goBaDig (ver
// msx.InstallBas2Rom), where msx.ResolveBas2RomPath finds it.
func runInstallBas2Rom() int {
	fmt.Fprintln(os.Stdout, "Baixando o MSXBAS2ROM (release oficial mais recente)...")
	exePath, version, err := msx.InstallBas2Rom()
	if err != nil {
		reportError(err)
		return 1
	}
	fmt.Fprintf(os.Stdout, "MSXBAS2ROM %s instalado: %s\n", version, exePath)
	return 0
}

// executeFileArg finds the filename argument right after an
// "--execute"/"-execute" flag, if present.
func executeFileArg(args []string) (string, bool) {
	for i, a := range args {
		if a == "--execute" || a == "-execute" {
			if i+1 < len(args) {
				return args[i+1], true
			}
			return "", false
		}
	}
	return "", false
}

// emulatorArg finds the backend name right after an "--emulator"/
// "-emulator" flag, anywhere in args ("" if absent) - unlike
// executeFileArg, this can appear before OR after --execute and its
// own filename (`goBaDig --emulator zesarux --execute prog.dzs` and
// `goBaDig --execute prog.dzs --emulator zesarux` both work), since
// it is an independent modifier, not --execute's own required
// argument. Added 2026-11-26 at the user's own request, so `execute`
// can pick a non-default emulator (ver dialect.go's own
// emulatorBackends).
func emulatorArg(args []string) string {
	for i, a := range args {
		if a == "--emulator" || a == "-emulator" {
			if i+1 < len(args) {
				return args[i+1]
			}
			return ""
		}
	}
	return ""
}

// stripEmulatorFlag removes "--emulator"/"-emulator" and the value
// right after it from args, if present - so file-argument detection
// (executeFileArg/compileFileArg) never mistakes that VALUE for the
// file to execute/compile, regardless of where "--emulator" appears
// relative to "--execute" or the filename itself. Run calls this
// before any other parsing sees args, after already reading the
// emulator name out with emulatorArg (which must run on the
// UNSTRIPPED args - it is what this function then removes).
func stripEmulatorFlag(args []string) []string {
	out := make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		if args[i] == "--emulator" || args[i] == "-emulator" {
			i++ // also skip its own value, if any
			continue
		}
		out = append(out, args[i])
	}
	return out
}

// runExecute implements `goBaDig --execute <arquivo.dmx>`/`goBaDig
// --execute <arquivo.dzx>`/`goBaDig --execute <arquivo.dzs>` - the
// user's own "edit/badig/execute" workflow vocabulary: compile, build
// whatever ready-to-run artifact its own dialect needs (an MSX test
// disk with AUTOEXEC.BAS, or just a ZX81 ".p"/Spectrum ".tap" file
// directly - ver internal/dialect) and open it in a real emulator so
// the user can try the program right away, same as goBaDig's own
// earlier "compilar" step already does for just the text/binary
// output files. backend selects an explicit `--emulator` name ("" for
// each dialect's own default - ver internal/dialect's own
// EmulatorBackends).
func runExecute(path, backend string) int {
	artifactPath, err := dialect.RunInEmulatorByExtension(path, backend)
	if err != nil {
		reportError(err)
		return 1
	}
	fmt.Fprintf(os.Stdout, "Gerado: %s\nAbrindo no emulador...\n", artifactPath)
	return 0
}
