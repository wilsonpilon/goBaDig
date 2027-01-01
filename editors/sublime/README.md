# goBaDig for Sublime Text (BASIC for MSX, ZX-81, ZX Spectrum)

Pacote novo para **Sublime Text 4** com realce de sintaxe e build
system para os seis modos de linguagem do goBaDig - Dignified e
classic de MSX, ZX-81 e ZX Spectrum. É uma extensão nova, independente
dos pacotes antigos do projeto Python original (`badig/<plataforma>/
Sublime Package`, mantidos em `badig/` só como referência histórica,
não distribuídos, não reaproveitados como estão) - mesma decisão já
tomada para a extensão de VS Code (`editors/vscode`). Ver `OUTLINE.md`,
Bloco 8.

## O que tem aqui

- **`syntaxes/*.tmLanguage`** - as seis gramáticas, convertidas
  automaticamente (script `scripts/convert_tmlanguage.py` neste
  diretório, gera o `.tmLanguage` em formato plist XML a partir do
  `.tmLanguage.json` do VS Code, byte a byte equivalente) a partir da
  mesma fonte de verdade da extensão de VS Code
  (`editors/vscode/syntaxes/*.tmLanguage.json`) - decisão do
  `OUTLINE.md` §5.5 ("gerar, quando possível, a partir da mesma fonte
  que alimenta o VSIX"). Cada `.tmLanguage` tem um `.sublime-settings`
  companheiro (mesmo nome base) só com a lista de extensões de arquivo
  associadas - convenção herdada dos pacotes Sublime antigos do
  projeto (`badig/zx81/Sublime Package/...`).
- **`config/*.tmPreferences`** - define o comentário de alternância
  rápida (`Ctrl+/`/`Cmd+/`) de cada uma das seis linguagens (`##` nos
  modos Dignified e no Spectrum clássico onde cabe, `'` no MSX clássico,
  `REM` no ZX-81/Spectrum clássico, onde não existe comentário de linha
  dedicado).
- **`snippets/*.sublime-completions`** - os mesmos trechos prontos da
  extensão de VS Code, só para os três modos Dignified (MSX, ZX-81,
  Spectrum) - o classic não tinha snippets próprios no VS Code também.
- **`build/goBaDig.sublime-build`** - um build system só, com
  `selector` cobrindo as seis linguagens (o goBaDig decide sozinho
  compilar ou rodar o DignifieR pela extensão do arquivo) e variantes
  (`Ctrl+Shift+B`/`Cmd+Shift+B`) para converter e abrir em cada
  emulador suportado (ZEsarUX, EightyOne, openMSX, fMSX, blueMSX+),
  além da conversão simples (`Ctrl+B`/`Cmd+B`). Erros com posição
  aparecem no painel de build apontáveis (mesmo `file_regex` da linha
  `arquivo:linha:coluna: error: mensagem` que alimenta o
  `problemMatcher` do VS Code).
- **`Default.sublime-commands`** - as mesmas ações na paleta de
  comandos (`Ctrl+Shift+P`/`Cmd+Shift+P`).
- **`messages.json`/`messages/install.txt`** - mensagem de boas-vindas
  na primeira instalação (convenção Package Control).

## Instalação

Não está na Package Control. Instalação manual:

1. Garanta que o binário `goBaDig`/`goBaDig.exe` esteja no `PATH` do
   sistema (ver `docs/INSTALLATION.md` no repositório principal). O
   build system chama `goBaDig` direto, sem caminho fixo - se preferir
   apontar para um caminho específico, copie `build/goBaDig.sublime-
   build` para o seu pacote `User` e troque o `"cmd"`.
2. Copie (ou crie um link simbólico para) esta pasta inteira
   (`editors/sublime`) para dentro da pasta de pacotes do Sublime Text
   (`Preferences: Browse Packages…`), com o nome `goBaDig`.
3. Abra um arquivo `.dmx`/`.amx`/`.dzx`/`.azx`/`.dzs`/`.azs` (ou
   variantes `.bad`/`.lmx`/`.asc`/`.dsp`/`.asp`) - a sintaxe é detectada
   automaticamente pela extensão.

## Testes

Nenhum teste automatizado ainda (diferente da extensão de VS Code, que
tem `npm test`) - Sublime não tem um executor de testes de gramática
embutido como o `vscode-textmate` usado lá. Validado manualmente abrindo
um arquivo de exemplo de cada uma das seis linguagens e conferindo o
realce visualmente. Ver `docs/BACKLOG.md` para a possibilidade futura de
um teste automatizado via `subprocess`/API de plugin do Sublime.

## Limitações conhecidas

- Sem variante "escolher emulador" com prompt interativo (ao contrário
  da extensão de VS Code) - `.sublime-build` não tem um mecanismo
  nativo de prompt de texto sem um plugin Python dedicado; em vez
  disso, há uma variante estática por emulador suportado.
- Sem publicação na Package Control por ora - instalação manual (ver
  acima). Ver `docs/BACKLOG.md`.
- MSX classic herda uma gramática de formato de "dump" hexadecimal
  (ver ressalva equivalente em `editors/vscode/README.md`) - mesma
  limitação conhecida, não específica deste pacote.
