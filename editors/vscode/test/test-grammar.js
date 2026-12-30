// Teste de fumaça + verificações pontuais de escopo pros 6 modos de
// linguagem da extensão unificada (3 plataformas x Dignified/classic).
// Generaliza
// o antigo test-grammar.js do módulo Spectrum (preservado abaixo,
// scopeName source.basic.spectrum[.classic], inalterado) pras 3
// plataformas - ver OUTLINE.md, Bloco 8, item "testes de gramática".
//
// MSX classic (source.msx-basic-classic) só tem o teste de fumaça
// (carrega e tokeniza sem lançar exceção): a gramática herdada trata
// de um formato de dump (endereço+bytes hex), não texto BASIC comum,
// e não foi totalmente mapeada ainda - ver nota pendente no Bloco 8.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const textmate = require('vscode-textmate');
const oniguruma = require('vscode-oniguruma');

const GRAMMAR_FILES = {
    'source.msx-basic-dignified': 'msx-dignified.tmLanguage.json',
    'source.msx-basic-classic': 'msx-classic.tmLanguage.json',
    'source.zx81-basic-dignified': 'zx81-dignified.tmLanguage.json',
    'source.zx81-basic-classic': 'zx81-classic.tmLanguage.json',
    'source.basic.spectrum': 'spectrum-dignified.tmLanguage.json',
    'source.basic.spectrum.classic': 'spectrum-classic.tmLanguage.json'
};

// language-configuration.json é JSONC no VS Code (comentários // são
// válidos) - os arquivos herdados do MSX trazem comentários de
// template; strip simples antes do JSON.parse estrito.
function readJsonc(file) {
    const raw = fs.readFileSync(file, 'utf8');
    const stripped = raw.replace(/("(?:\\.|[^"\\])*")|\/\/[^\n]*/g, (match, str) => str || '');
    return JSON.parse(stripped);
}

async function main() {
    const manifest = readJsonc(path.join(__dirname, '..', 'package.json'));
    const tasks = readJsonc(path.join(__dirname, '..', '.vscode', 'tasks.json'));

    assert.equal(manifest.contributes.languages.length, 6, 'as 6 linguagens namespaced devem existir');
    for (const language of manifest.contributes.languages) {
        assert(language.id.startsWith('badig-'), `${language.id} deveria ter o prefixo badig-`);
        assert(language.configuration.startsWith('./config/'));
        const configuration = readJsonc(path.join(__dirname, '..', language.configuration));
        assert(configuration.comments && configuration.comments.lineComment);
        assert(Array.isArray(configuration.brackets));
    }
    for (const grammar of manifest.contributes.grammars) {
        assert(GRAMMAR_FILES[grammar.scopeName], `scopeName desconhecido: ${grammar.scopeName}`);
    }

    assert(Array.isArray(tasks.tasks) && tasks.tasks.length === 3);
    const build = tasks.tasks.find(task => task.group && task.group.kind === 'build');
    const run = tasks.tasks.find(task => task.group && task.group.kind === 'test');
    assert(build && build.args.includes('${file}') && !build.args.includes('--execute'));
    assert(run && run.args.includes('--execute') && run.args.includes('${file}'));
    assert.equal(tasks.command, '${config:badig.exePath}');

    const bytes = fs.readFileSync(require.resolve('vscode-oniguruma/release/onig.wasm'));
    await oniguruma.loadWASM(bytes.buffer.slice(bytes.byteOffset, bytes.byteOffset + bytes.byteLength));
    const registry = new textmate.Registry({
        onigLib: Promise.resolve({
            createOnigScanner: patterns => new oniguruma.OnigScanner(patterns),
            createOnigString: value => new oniguruma.OnigString(value)
        }),
        loadGrammar: async scope => {
            const name = GRAMMAR_FILES[scope];
            return textmate.parseRawGrammar(
                fs.readFileSync(path.join(__dirname, '..', 'syntaxes', name), 'utf8'), name);
        }
    });

    const scopesAt = (tokens, index) =>
        tokens.find(token => token.startIndex <= index && token.endIndex > index).scopes;

    // MSX Dignified: comentário "'", string + comentário "##" (cada
    // marcador consome o resto da linha, então cada caso fica numa
    // linha própria para não um mascarar o outro).
    {
        const grammar = await registry.loadGrammar('source.msx-basic-dignified');
        const commentLine = 'x=1 \'a comment';
        const commentTokens = grammar.tokenizeLine(commentLine).tokens;
        assert(scopesAt(commentTokens, commentLine.indexOf('\'')).includes('comment.msx-basic-dignified'));

        const stringLine = 'print "quoted" ## trailing comment';
        const stringTokens = grammar.tokenizeLine(stringLine).tokens;
        assert(scopesAt(stringTokens, stringLine.indexOf('quoted')).includes('string.quoted.double.msx-basic-dignified'));
        assert(scopesAt(stringTokens, stringLine.indexOf('##')).includes('comment.msx-basic-dignified'));
    }

    // MSX classic: só fumaça - não lança e devolve tokens.
    {
        const grammar = await registry.loadGrammar('source.msx-basic-classic');
        const tokens = grammar.tokenizeLine('10 PRINT "HI"').tokens;
        assert(Array.isArray(tokens) && tokens.length > 0);
    }

    // ZX81 Dignified: remtag, keyword, string, hex escape.
    {
        const grammar = await registry.loadGrammar('source.zx81-basic-dignified');
        const line = '##BB:EXPORT_FILE=out.azx';
        const remtagTokens = grammar.tokenizeLine(line).tokens;
        assert(scopesAt(remtagTokens, 0).includes('comment.line.remtag.zx81-basic-dignified'));

        const code = 'print "hi\\{41}": goto start';
        const codeTokens = grammar.tokenizeLine(code).tokens;
        assert(scopesAt(codeTokens, code.indexOf('print')).includes('keyword.control.zx81-basic-dignified'));
        assert(scopesAt(codeTokens, code.indexOf('"hi')).includes('string.quoted.double.zx81-basic-dignified'));
        assert(scopesAt(codeTokens, code.indexOf('\\{41}')).includes('constant.character.escape.hex.zx81-basic-dignified'));
    }

    // ZX81 classic: keyword, função nativa, REM.
    {
        const grammar = await registry.loadGrammar('source.zx81-basic-classic');
        const line = '10 PRINT CHR$ 65: REM done';
        const tokens = grammar.tokenizeLine(line).tokens;
        assert(scopesAt(tokens, line.indexOf('PRINT')).includes('keyword.control.zx81-basic-classic'));
        assert(scopesAt(tokens, line.indexOf('CHR$')).includes('support.function.zx81-basic-classic'));
        assert(scopesAt(tokens, line.indexOf('REM')).includes('comment.line.rem.zx81-basic-classic'));
    }

    // ZX Spectrum (Dignified e classic): teste completo herdado do
    // módulo Spectrum original, inalterado.
    for (const scope of ['source.basic.spectrum', 'source.basic.spectrum.classic']) {
        const grammar = await registry.loadGrammar(scope);
        const line = 'PRINT "REM ""HI"" 123"; LEN a$: REM 456';
        const tokens = grammar.tokenizeLine(line).tokens;
        const at = index => scopesAt(tokens, index);
        assert(at(line.indexOf('REM')).includes('string.quoted.double.basic.spectrum'));
        assert(at(line.indexOf('""')).includes('constant.character.escape'));
        assert(at(line.indexOf('LEN')).includes('support.function.basic.spectrum'));
        assert(at(line.lastIndexOf('REM')).includes('comment.line.basic.spectrum'));
        assert(!at(line.indexOf('123')).includes('constant.numeric.basic.spectrum'));
        const native = 'RUN:LIST:NEW:CONTINUE:OUT 254,BIN 1010';
        const nativeTokens = grammar.tokenizeLine(native).tokens;
        const nativeAt = index => scopesAt(nativeTokens, index);
        for (const command of ['RUN', 'LIST', 'NEW', 'CONTINUE', 'OUT']) {
            assert(nativeAt(native.indexOf(command)).includes('keyword.control.basic.spectrum'));
        }
        assert(nativeAt(native.indexOf('BIN')).includes('keyword.operator.basic.spectrum'));
        assert(nativeAt(native.indexOf('1010')).includes('constant.numeric.basic.spectrum'));
    }

    registry.dispose();
    console.log('6 modos de linguagem, 6 gramáticas e o modelo de tasks.json (sem Python/-id) verificados.');
}

main().catch(error => {
    console.error(error);
    process.exitCode = 1;
});
