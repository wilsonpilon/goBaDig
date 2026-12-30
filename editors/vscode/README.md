# Basic Dignified (goBaDig) — extensão única para VS Code

Uma única extensão VSIX para os três dialetos do Basic Dignified -
**MSX**, **ZX-81** e **ZX Spectrum** - Dignified e classic, substituindo
as três extensões separadas que o projeto Python original mantinha
(`badig/<plataforma>/VSCode Extension`, mantidas em `badig/` só como
referência histórica, não distribuídas). Ver `OUTLINE.md`, Bloco 8.

## O que mudou em relação às 3 extensões antigas

- **Um `package.json` só**, com os 6 modos de linguagem (Dignified +
  classic de cada plataforma) sob IDs namespaced: `badig-msx-dignified`,
  `badig-msx-classic`, `badig-zx81-dignified`, `badig-zx81-classic`,
  `badig-spectrum-dignified`, `badig-spectrum-classic`.
- **Uma configuração só, `badig.exePath`** - caminho para o executável
  `goBaDig` (ou simplesmente `goBaDig`/`goBaDig.exe`, se já estiver no
  `PATH`). As antigas `badigPath`/`pythonInterpreter` (MSX/ZX-81) e
  `spectrum-basic.python`/`spectrum-basic.badigPath`/
  `spectrum-basic.model`/`spectrum-basic.emulatorPath` (Spectrum) somem:
  o goBaDig é um binário único, não depende de Python, e já resolve
  modelo/emulador/etc. pelas próprias opções persistidas (`set`/painel
  de configuração) ou por remtag no fonte (`##BB:SP_MODEL=128`, por
  exemplo) - não pela extensão.
- **As 3 tarefas de `tasks.json` valem para os 3 dialetos ao mesmo
  tempo**: o goBaDig escolhe sozinho compilar (Dignified→classic+
  binário) ou rodar o DignifieR (classic→Dignified) pela extensão do
  arquivo - não precisa mais de `-id msx`/`-id zx81`/`-id zxspectrum`
  nem de tarefas por plataforma.
- **Erros de compilação apontáveis pelo editor**: o goBaDig agora
  também imprime uma linha `arquivo:linha:coluna: error: mensagem`
  (além do texto legível de sempre) quando o erro tem posição - o
  `problemMatcher` contribuído (`$basicDignifiedProblem`) lê essa linha
  e abre o arquivo certo na linha certa, igual um compilador comum.

## Instalação

1. Empacote com `npm ci && npm run package` (gera o `.vsix`) e instale
   com **Extensions: Install from VSIX**, ou publique na loja (Bloco 8,
   item em aberto).
2. Se `goBaDig`/`goBaDig.exe` não estiver no `PATH`, configure
   `badig.exePath` com o caminho completo.
3. Copie [`.vscode/tasks.json`](.vscode/tasks.json) para a pasta
   `.vscode` do **seu** projeto (instalar a extensão não copia tarefas
   para o workspace - é assim que o VS Code funciona). Não sobrescreva
   tarefas que você já tenha lá.

## Tarefas

- **Basic Dignified: Converter** (grupo *build*, `Ctrl+Shift+B`) -
  `goBaDig ${file}`.
- **Basic Dignified: Converter e executar no emulador** (grupo *test*,
  `Ctrl+Shift+Alt+B`) - `goBaDig --execute ${file}`.
- **Basic Dignified: Converter e executar (escolher emulador)** - pede
  o nome do emulador (`openmsx`/`fmsx`/`bluemsx+` no MSX,
  `eightyone`/`zesarux` em ZX-81/Spectrum) e roda
  `goBaDig --execute --emulator <nome> ${file}`.

Todas valem tanto para um arquivo Dignified (`.dmx`/`.dzx`/`.dzs`, ou
variantes `.bad`/`.dsp`) quanto para um classic numerado
(`.amx`/`.azx`/`.azs`, ou variantes `.lmx`/`.asc`/`.asp`) - o sentido da
conversão é decidido pela extensão do arquivo, dentro do próprio
goBaDig.

## Temas

Os 7 temas trazidos da extensão MSX original (`Dignified Boxy Ocean[
Dim]`, `Dignified Material Oceanic Next`, `Dignified Monokai`,
`MSX Blue`/`Dark`/`Light`) são incluídos na extensão unificada - decisão
registrada no `OUTLINE.md` (Bloco 8): bundle direto, sem extensão de
tema separada, já que o custo de mantê-los juntos é baixo.

## Testes

`npm test` roda [`test/test-grammar.js`](test/test-grammar.js): valida
as 6 linguagens/configurações do `package.json`, o modelo de
`tasks.json` (sem `-id`/Python), e tokeniza um trecho de cada uma das 6
gramáticas (MSX classic só com teste de fumaça por ora - gramática
herdada em formato de dump, ainda não mapeada a fundo; ver `OUTLINE.md`
Bloco 8). Não executado nesta sessão por falta de Node.js na máquina -
revisado manualmente contra cada gramática, mas pendente de rodar de
verdade na primeira oportunidade.

## Limitações conhecidas

- Publicação na loja oficial do VS Code (Bloco 8, item de processo) e
  testes de gramática mais completos para MSX classic continuam em
  aberto.
- A coluna do `problemMatcher` conta posição de caractere, não TABs já
  expandidos - mesma ressalva já registrada para a GUI (`OUTLINE.md`).
