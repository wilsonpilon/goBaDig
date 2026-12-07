# VENICE.md — contexto do projeto goBaDig para a Venice.AI

> Este arquivo foi escrito para dar a uma IA externa (Venice.AI), sem
> nenhum acesso ao histórico de desenvolvimento deste repositório, todo
> o contexto necessário para trabalhar numa tarefa específica: **criar
> um plugin/extensão que se encaixe no menu principal do programa, seja
> usável a partir do editor de texto embutido, e também possa abrir
> como uma janela separada**. Tudo que este documento descreve reflete
> o estado real do código em `venice/` (cópia só dos fontes, sem
> binários/build/terceiros) que acompanha este arquivo.
>
> O código-fonte (comentários, nomes de função, etc.) está em
> **inglês**. A documentação de projeto (`OUTLINE.md`, `CHANGELOG.md`,
> este arquivo) está em **português**. Não é inconsistência, é só a
> convenção que o autor usa.

---

## 1. O que é o goBaDig

**goBaDig** (Basic Dignified Suite, em Go) é um **pré-processador de
BASIC** para três computadores de 8 bits clássicos — **MSX**, **ZX81**
e **ZX Spectrum** — com três interfaces (CLI, TUI, GUI).

A ideia central ("Basic Dignified"): você escreve BASIC numa sintaxe
moderna — sem números de linha, com labels (`{nome}`), macros
(`DEFINE`), includes (`INCLUDE`), nomes de variável longos, uma espécie
de função (`FUNC`/`RET`), operadores compostos, `TRUE`/`FALSE` — e o
programa converte isso para:

1. A **listagem "Classic"** numerada (texto, o BASIC de verdade da
   plataforma: números de linha reais, variáveis renomeadas pro limite
   de cada máquina, etc.).
2. O **binário/mídia tokenizado** pronto pra rodar: `.BMX` (MSX, disco
   MSX-DOS/FAT12), `.p` (ZX81, imagem de memória completa), `.TAP`/
   `.TZX` (ZX Spectrum, fita Sinclair).
3. Opcionalmente, abre isso **num emulador real de verdade** (openMSX/
   fMSX/blueMSX+ no MSX; EightyOne/ZEsarUX no ZX81/Spectrum).

É uma **reescrita em Go** de um projeto Python mais antigo do mesmo
autor (`basic-dignified`, de Farique + extensões ZX81/ZX Spectrum do
próprio autor deste repositório), com o objetivo de virar um
**executável único**, sem depender de Python/venv.

Projeto **estritamente pessoal/hobby** (ver manifesto no fim do
`README.md`) — não existe "comunidade de usuários" ou processo formal
de contribuição; é um usuário só, trabalhando com ajuda de IA.

## 2. Como foi construído — arquitetura geral

```
Fonte "Dignified" (.dmx/.dzx/.dzs)
   │
   ▼  internal/core (Lex → Parse → Generate, genérico às 3 plataformas)
   │  DEFINE/FUNC/RET/DECLARE/KEEP/INCLUDE, labels/loop labels,
   │  numeração de linha, alocação de variável, comentários, fusão por ':'
   ▼
Listagem "Classic" numerada (.amx/.azx/.azs)
   ▼  internal/platforms/{msx,zx81,zxspectrum} (tokenizer específico)
   ▼
Binário/mídia (.bmx / .p / .tap/.tzx)  ──opcional──▶  emulador real
```

- **Linguagem**: Go. Sem dependências C/CGO no caminho principal MSX/
  ZX81/ZX Spectrum — só a **GUI** (Fyne) precisa de CGO/gcc pra
  compilar.
- **Config/persistência**: **SQLite puro-Go** (`modernc.org/sqlite`,
  sem CGO) — guarda temas, catálogo de opções de compilação (globais e
  por projeto) e projetos salvos. Ver `internal/config`.
- **TUI**: `github.com/rivo/tview` + `github.com/gdamore/tcell/v2`,
  visual retrô estilo Turbo Pascal 7 / Norton Commander (menu
  suspenso, janelas com sombra, "system box" `[■]` no canto).
- **GUI**: `fyne.io/fyne` — ainda é majoritariamente um stub (abre/
  fecha, seletor de tema, os 4 painéis de configuração; **nenhum
  comando de compilação/execução real ainda**).
- **CLI**: parser de argumentos próprio + um modo console interativo
  (`--cli`, com autocomplete/histórico).

### 2.1 As três plataformas (dialetos)

| Plataforma | Dignified | Classic | Binário/mídia | Alocação de variável |
| --- | --- | --- | --- | --- |
| MSX | `.DMX` | `.AMX` | `.BMX` (disco) | 2 letras (`aa`..`zz`) |
| ZX81 | `.DZX` | `.AZX` | `.p` (imagem de memória) | 1 letra, Z→A |
| ZX Spectrum | `.DZS` | `.AZS` | `.TAP`/`.TZX` | por categoria (escalar/string/array) |

Cada plataforma implementa seu próprio `Description`/`Lexer`/`Parser`/
tokenizer em `internal/platforms/<id>/`, reaproveitando o máximo
possível de `internal/core`. ZX81 e ZX Spectrum "herdam" de MSX no
sentido de que reusam a mesma infraestrutura core, não que haja herança
de classes (Go não tem) — é composição de structs + funções.

### 2.2 As três superfícies de uso

| Interface | Pacote | Framework | Estado |
| --- | --- | --- | --- |
| CLI direto (`goBaDig arquivo.dmx`) | `internal/cli` | nenhum (flags próprias) | completo |
| Console interativo (`--cli`) | `internal/cli` | nenhum | completo |
| TUI (menu suspenso em modo texto) | `internal/tui` | tview/tcell | avançada |
| GUI (janelas gráficas) | `internal/gui` | Fyne | stub |

**A tarefa da Venice provavelmente mexe na TUI** (`internal/tui`), já
que é ali que o menu suspenso de verdade, o editor de texto funcional
e o padrão de "janela flutuante" já existem e funcionam. A GUI
(`internal/gui`) ainda não tem essas peças prontas (sem editor próprio,
sem gerenciador de arquivos) — ver seção 5 se o plano for mexer nela em
vez da TUI.

## 3. Estado atual do projeto (o que já está pronto)

Versão publicada mais recente no momento em que este arquivo foi
gerado: **v1.62.0**.

- **Motor de conversão (3 plataformas)**: **completo e validado byte a
  byte** contra o projeto Python original. Ciclo
  editar→compilar→executar-num-emulador-real funciona nas 3
  plataformas via CLI, console e TUI.
- **CLI**: fechado por completo — todo o catálogo de opções de
  compilação (comuns + por plataforma, 5 relatórios de depuração,
  nível de verbosidade) é aplicável por flag de uma chamada só ou
  persistido via `set`/`settings`.
- **TUI** (`internal/tui`, `internal/editor`, `internal/filemanager`):
  - Menu suspenso principal (`File`/`Editor`/`Setup`/`Help`) — ver
    seção 4.1.
  - **WibEdit**: editor de texto completo embutido (múltiplas janelas/
    split, syntax highlight pros 3 dialetos + Z80/asMSX, autocomplete,
    busca/substituição, blocos, impressão/PDF, manual embutido
    `Shift+F1`, shell embutido). Ver seção 4.2.
  - **Gerenciador de arquivos** de dois painéis (Norton-Commander-
    style): compila/executa/cria/move/copia/apaga arquivos e projetos,
    abre arquivos no WibEdit. Ver seção 4.3.
  - 4 painéis de configuração (`Setup > Basic Dignified/MSX/ZX81/ZX
    Spectrum`), com override de opção por projeto.
  - Seletor de tema (6 temas, cada um com paleta de 9 cores).
  - 2 lacunas conhecidas (não bloqueiam a tarefa da Venice): sem
    pré-processamento em lote (só 1 arquivo por vez), gerenciador de
    arquivos só move diretório, não copia.
- **GUI**: só abre/fecha, seletor de tema e os 4 painéis de
  configuração — **nenhum comando de compilação/execução real**, sem
  editor de texto próprio, sem gerenciador de arquivos.
- **VSIX (VSCode)**: ainda não existe (objetivo futuro do projeto,
  fora do escopo atual).

## 4. O que a Venice precisa saber para construir o plugin

A pedido do usuário: **um item novo no menu principal**, que funcione
**(a)** integrado ao editor de texto (WibEdit) e **(b)** também como
uma **janela separada** (um painel/diálogo flutuante independente). As
subseções abaixo descrevem exatamente os pontos de extensão que já
existem no código para isso, com os arquivos reais.

### 4.1 O menu principal (`internal/tui/tui.go`)

O shell principal da TUI é construído dentro de `run()` em
`internal/tui/tui.go` (~670 linhas, é o arquivo-chave pra entender o
"main menu"). A barra de menu é só uma lista de `menuDef`:

```go
type menuItem struct {
    icon   string
    label  string
    action func()
}

type menuDef struct {
    icon  string
    label string
    items []menuItem
}

menus := []menuDef{
    {icon: chrome.IconFile, label: "File", items: []menuItem{
        {chrome.IconFolder, "File Manager", nil},
        {chrome.IconExit, "Exit", func() { app.Stop() }},
    }},
    {icon: chrome.IconEdit, label: "Editor", items: []menuItem{{chrome.IconEdit, "Open", nil}}},
    {icon: chrome.IconSetup, label: "Setup", items: []menuItem{ /* ... */ }},
    {icon: chrome.IconHelp, label: "Help", items: []menuItem{{chrome.IconAbout, "About", nil}}},
}
```

Cada `menuItem.action` é atribuído **depois**, numa segunda passada
(`menus[0].items[0].action = openFileManager`, etc.) — porque a ação
geralmente fecha sobre variáveis (`pages`, `app`, `fm`, `ed`, ...) que
só existem depois de construídas. **Adicionar um item de menu novo é
literalmente**: acrescentar um `menuDef` (um novo menu suspenso, ex.
"Plugins") ou um `menuItem` dentro de um existente, e depois atribuir
seu `action` como uma closure que abre a janela/página da Venice.

A navegação (`Alt+letra`, setas, F10, Enter) já é genérica — não
precisa tocar nela pra adicionar um item.

O layout de telas usa `tview.Pages` (variável `pages`): cada tela
cheia do programa (desktop, editor, gerenciador de arquivos, um
diálogo) é uma "page" nomeada, trocada com `pages.SwitchToPage(nome)` /
mostrada por cima com `pages.AddPage(nome, primitivo, resizable,
visible)`. Uma "janela separada" nova pode ser:

- **Uma página cheia própria** (como `editor`/`filemanager`): soma-se
  ao `pages` com `pages.AddPage("plugin-x", meuComponente, true,
  false)` e troca-se pra ela com `pages.SwitchToPage("plugin-x")`.
- **Um diálogo flutuante por cima da tela atual** (como o seletor de
  tema ou os painéis de Setup): ver o padrão em
  `showThemePicker`/`openOptionsPanel` dentro do mesmo arquivo — um
  `tview.Form` (ou qualquer `tview.Primitive`) dentro de um
  `tview.NewGrid().SetRows(0, altura, 0).SetColumns(0, largura, 0)`
  centralizado, chrome aplicado via `chrome.WindowChrome(...)` (ver
  4.4), adicionado como page própria por cima (`pages.AddPage(...,
  true, true)`), com foco (`app.SetFocus(...)`) e um `closeDialog`
  que remove a page e devolve o foco.

Roteamento de teclado: `app.SetInputCapture(...)` (perto do fim de
`run()`) decide pra quem a tecla vai, checando `pages.GetFrontPage()`
— `"editor"` manda pro `ed.Capture`, `"filemanager"` manda pro
`fm.Capture`, senão trata o menu suspenso. **Um novo componente de
página cheia com teclas próprias precisa de uma entrada nova nesse
switch**, igual a como `editor`/`filemanager` já funcionam (procure
por `name, _ := pages.GetFrontPage()` em `tui.go`).

### 4.2 O editor de texto embutido — WibEdit (`internal/editor`)

Pacote `edit` (nome interno), ~40 arquivos Go, é um editor de texto
completo e independente, portado de um editor próprio do autor
(WibEdit). Pontos relevantes pra um plugin que precise "usar o editor
de textos":

- **Tipo central**: `Editor` (`internal/editor/editor.go`), embute
  `*tview.Pages`. Construído com:
  ```go
  func NewEditor(app *tview.Application, onClose func()) *Editor
  ```
  `onClose` é chamado quando o usuário fecha o editor (Esc/menu) — é
  assim que `internal/tui` sabe pra qual page voltar.
- **API pública relevante pra integração externa**:
  - `func (e *Editor) OpenFile(path string) error` — carrega um
    arquivo do disco na janela ativa do editor. É exatamente o que
    `internal/filemanager` chama quando o usuário aperta F4 num
    arquivo (ver `tui.go`, o callback passado a
    `filemanager.NewFileManager`).
  - `func (e *Editor) Input() tview.Primitive` — a área de texto em si
    (pra dar foco: `app.SetFocus(ed.Input())`).
  - `func (e *Editor) Capture(event *tcell.EventKey) *tcell.EventKey`
    — o hook de teclado do editor; é isso que `internal/tui` encaminha
    quando a page ativa é `"editor"`.
  - O `Editor` já suporta **múltiplas janelas internas** (split), menu
    próprio (F-teclas e um menu suspenso próprio com `menuOrder:
    []rune{'F','B','T','S','P','V','O','M','H'}` — File/Block/Tools/
    Search/Print/View(?)/Options/Modify(?)/Help), diálogos modais
    próprios (`internal/editor/dialog.go`), autocomplete
    (`autocomplete.go`), highlight de sintaxe por dialeto
    (`syntax.go`/`syntax_keywords*.go`), manual embutido
    (`view_man.go`), impressão/PDF (`pdf_export.go`, `printer*.go`).
  - **Importante**: o `Editor` mantém sua **própria paleta de cores
    fixa** (`setDisplayPalette`), independente do tema da TUI — não
    reage a `Setup > Install`. Um plugin que abra uma janela separada
    fora do editor deve, em vez disso, seguir a paleta do tema ativo
    da TUI (`palette`/`paletteFor` em `tui.go`), igual ao gerenciador
    de arquivos faz (ver 4.3).
- Se o plugin precisa **adicionar um comando/menu DENTRO do próprio
  WibEdit** (não só no menu principal da TUI), o ponto de entrada é
  `internal/editor/commands.go` (tabela de `commandSpec`) +
  `internal/editor/editor.go` (`menu`/`available`/`execute` — o
  despachante de comandos) — mas ler esses arquivos por completo antes
  de tocar neles; são o núcleo mais denso do projeto.

### 4.3 O gerenciador de arquivos (`internal/filemanager`)

Modelo de referência de "componente de página cheia, com tema próprio,
que se comunica com o editor": `FileManager`
(`internal/filemanager/filemanager.go`), construído com:

```go
func NewFileManager(app *tview.Application, store *config.Store,
    colors Colors, onOpenInEditor func(path string), onClose func()) *FileManager
```

- Embute `*tview.Pages` (página `"main"` + diálogos próprios).
- `Capture(event) *tcell.EventKey` — mesmo contrato do `Editor`.
- `SetColors(colors)` — reage a troca de tema (chamado por
  `internal/tui` depois de `Setup > Install > Apply`); é o padrão a
  seguir se o plugin precisa respeitar o tema ativo.
- `onOpenInEditor(path)` é chamado com o caminho escolhido (F4) — em
  `tui.go`, esse callback chama `ed.OpenFile(path)` e troca a page pra
  `"editor"`. Esse é o fio que liga "gerenciador de arquivos" →
  "editor" → de volta; um plugin que precise abrir um arquivo no
  WibEdit a partir de outro lugar deve seguir exatamente esse padrão.

### 4.4 Chrome visual compartilhado (`internal/chrome`)

Pacote pequeno (119 linhas) com os únicos helpers visuais que TODO
componente de tela cheia/janela flutuante da TUI usa, pra manter a
mesma identidade visual Turbo-Vision/Norton:

- `chrome.Icon*` — glifos Unicode usados como ícone de menu (ex.
  `IconSetup = "⚙"`). Escolha um ícone consistente (ou adicione um
  novo `IconXxx`) pro item de menu da Venice.
- `chrome.AttachShadow(box *tview.Box)` — sombra em L no canto inferior
  direito, estilo Turbo Vision.
- `chrome.WindowChrome(box *tview.Box, icon, title string, titleColor
  tcell.Color)` — transforma uma `*tview.Box` com borda numa "janela"
  completa: `[■]` no canto, ícone+título na borda superior, sombra.
  **É isso que toda janela flutuante nova deveria chamar** (é o que
  `showThemePicker`/`openOptionsPanel` fazem com seus próprios
  `tview.Form`).
- `chrome.DesktopShade`/`chrome.BannerRule` — só usados pelo desktop de
  fundo, não relevantes pra um plugin.

### 4.5 Tema/paleta (`internal/theme`)

`theme.Theme`/`theme.Palette` (9 cores: Background/Foreground/Surface/
Primary/Hover/Selection/Muted/Border/Error, cada uma um hex `#RRGGBB`).
`theme.CatalogFor(theme.ModeTUI)` lista os 6 temas disponíveis pra TUI
(cada GUI theme vira automaticamente uma variante TUI/CLI com ID
prefixado). Se o plugin desenha sua própria janela respeitando o tema,
reuse a conversão já pronta em `tui.go`: `paletteFor(activeTheme)` dá
um `palette{menuBg, menuFg, desktopBg, desktopFg, desktopPattern,
dialogBg, dialogFg, highlight, border}` em `tcell.Color` já resolvido —
é exatamente o que todo diálogo (`showThemePicker`, `showError`,
`openOptionsPanel`) usa pra se colorir.

### 4.6 Persistência (`internal/config`, SQLite)

`config.Store` (`internal/config`, aberto via `config.OpenDefault()`
em `tui.go`) é o único acesso a banco do programa — SQLite puro-Go, um
arquivo no diretório de config do usuário (não ao lado do executável).
Tabelas existentes: `themes`, `options`/`project_options`, `projects`.
**Se o plugin da Venice precisar guardar configuração própria** (ex.
preferências do plugin), o padrão certo é adicionar uma tabela/pacote
seguindo a mesma forma de `internal/config/options.go` (CREATE TABLE
IF NOT EXISTS + Get/Set/List) em vez de inventar um mecanismo de
arquivo separado — mantém tudo num lugar só.

### 4.7 Entry point (`cmd/goBaDig/main.go`)

```go
switch cli.Parse(args) {
case cli.ModeTUI:
    tui.Run()
case cli.ModeGUI:
    gui.Run()
case cli.ModeConsole:
    cli.RunConsole(os.Stdin, os.Stdout)
}
```

`tui.Run()` chama o `run()` descrito na seção 4.1 — é por aqui que o
programa entra na TUI quando executado sem argumentos de arquivo.

## 5. Se a tarefa for na GUI (Fyne) em vez da TUI

`internal/gui` (pacote `gui`, ~500 linhas em 4 arquivos: `gui.go`,
`theme.go` + testes) só tem hoje: janela principal com menu nativo
Fyne (`File > Exit`, `Help > About`), seletor de tema, e os 4 painéis
de configuração (`Setup > ...`). **Não existe editor de texto nem
gerenciador de arquivos na GUI ainda** — se o pedido à Venice for
"editor de texto" especificamente, é quase certo que a referência seja
a TUI (seção 4.2), não a GUI. Confirme com o usuário antes de assumir
Fyne.

## 6. Convenções do projeto (pra manter consistência)

- **Comentários/identificadores de código em inglês**; documentação de
  projeto em português.
- Sem dependências externas de runtime no caminho CLI/TUI (SQLite é
  puro Go); só a GUI precisa de CGO/gcc.
- Visual TUI: sempre Turbo-Vision/Norton-Commander (menus suspensos,
  janelas com `[■]` + sombra, sem bordas arredondadas, sem emoji fora
  da paleta de glifos já definida em `internal/chrome`).
- Cada componente de tela cheia (editor, gerenciador de arquivos, e
  qualquer novo "window") segue o mesmo molde: embute `*tview.Pages`,
  construtor recebe `(*tview.Application, ..., onClose func())`,
  expõe `Capture(*tcell.EventKey) *tcell.EventKey` pro roteamento
  central em `tui.go`.
- Versionamento do projeto principal é `X.Y.Z` customizado (não
  SemVer) — **não relevante pro código que a Venice vai escrever**,
  é só convenção de release do autor.

## 7. Conteúdo de `venice/` (anexo a este arquivo)

`venice/` é uma cópia **só dos arquivos-fonte necessários pra entender
e compilar o projeto** — sem o executável, sem `dist/`/`resource/`/
`badig/`/`current/` (build output, material de terceiros, projeto
Python original, build de desenvolvimento local), sem `.git`:

```
venice/
├── go.mod, go.sum          — módulo Go (github.com/wilsonpilon/goBaDig)
├── cmd/goBaDig/main.go     — entry point (seção 4.7)
├── internal/               — todo o código do programa (199 arquivos .go)
│   ├── core/                — motor Lex/Parse/Generate compartilhado
│   ├── platforms/{msx,zx81,zxspectrum}/ — dialeto + tokenizer de cada plataforma
│   ├── dialect/              — escolhe a plataforma pela extensão do arquivo
│   ├── config/               — SQLite: temas, opções, projetos
│   ├── options/              — catálogo de opções de compilação (schema)
│   ├── theme/                — paletas de cor dos 6 temas
│   ├── chrome/               — helpers visuais Turbo-Vision compartilhados
│   ├── tui/                  — shell da TUI, menu principal (seção 4.1)
│   ├── editor/                — WibEdit, o editor de texto embutido (seção 4.2)
│   ├── filemanager/          — gerenciador de arquivos de 2 painéis (seção 4.3)
│   ├── gui/                   — shell da GUI Fyne (stub, seção 5)
│   ├── cli/                   — CLI direto + console interativo
│   ├── man/                   — manual embutido (Shift+F1 no editor, `man` no CLI)
│   ├── about/, version/       — texto "About" e versão do programa
│   └── printpdf/               — exportação de PDF do editor
└── docs/man/                — fontes Markdown do manual embutido
    (embed.go + badig.md/asmsx.md — precisam estar aqui porque
    `go:embed` não alcança diretórios fora do próprio pacote)
```

Para compilar só o caminho CLI/TUI (sem GUI/CGO):

```
go build ./cmd/goBaDig   # build completo, PRECISA de gcc em PATH (Fyne/CGO)
go build ./internal/...  # compila os pacotes individualmente, sem link final
go vet ./...
go test ./...
```

Se o ambiente da Venice não tiver `gcc`/toolchain C disponível, o link
final de `cmd/goBaDig` (que importa `internal/gui`, que importa Fyne)
vai falhar por causa do CGO da GUI — isso **não é um erro do código**,
é só a GUI exigindo CGO; os pacotes relevantes pra esta tarefa
(`internal/tui`, `internal/editor`, `internal/filemanager`,
`internal/chrome`, `internal/theme`, `internal/config`) são 100% Go
puro e compilam/testam isoladamente sem problema
(`go build ./internal/tui/... ./internal/editor/... ./internal/filemanager/...`).
