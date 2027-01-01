# Manual do goBaDig

> Este manual acompanha o projeto desde a fase de planejamento. Seções
> marcadas **(pendente)** ainda não se aplicam porque a funcionalidade
> correspondente não foi implementada — ver `OUTLINE.md` para o estado
> real de cada bloco de trabalho. Não assuma que uma seção preenchida
> aqui descreve código já existente sem conferir o `OUTLINE.md`.

## Sumário

1. [Visão geral](#1-visão-geral)
2. [Requisitos](#2-requisitos)
3. [Download](#3-download)
4. [Compilar a partir do código-fonte](#4-compilar-a-partir-do-código-fonte)
5. [Executar](#5-executar)
6. [Converter um programa Dignified](#6-converter-um-programa-dignified)
7. [Rodar em um emulador](#7-rodar-em-um-emulador)
8. [Testes](#8-testes)
9. [Integração com editores](#9-integração-com-editores)
10. [Solução de problemas](#10-solução-de-problemas)

---

## 1. Visão geral

**goBaDig** é um pré-processador de BASIC para as plataformas **MSX**,
**ZX81** e **ZX Spectrum**, reescrito em Go a partir da *Basic Dignified
Suite* original (Python, por Farique), com extensões para ZX81 e ZX
Spectrum já incorporadas. Converte código-fonte "Dignified" (sem números
de linha, com labels, macros, nomes longos, etc.) para BASIC clássico
numerado e, opcionalmente, para o binário tokenizado/empacotado em fita
de cada plataforma, pronto para rodar em um emulador.

Três formas de uso: **CLI** (linha de comando, scriptável), **TUI**
(terminal interativo, `tview`/`tcell`) e **GUI** (`Fyne`). Configuração,
palavras-chave e opções ficam em **SQLite**. Para instalar, ver
[`INSTALLATION.md`](INSTALLATION.md); para a referência completa da
linguagem Dignified em si (sintaxe, por dialeto), ver
[`BASIC_DIGNIFIED.md`](BASIC_DIGNIFIED.md).

**Compatibilidade com o BADIG Python original** (auditoria de
2026-11-28, CLI/TUI - ver `OUTLINE.md`, início da seção 7, para o
detalhamento completo por plataforma): cerca de **75-85% do
comportamento do projeto original já está portado e testado**. O que
realmente muda o resultado de uma conversão - Lexer, as 5 passes do
Parser, `DEFINE`/`FUNC`/`RET`/`DECLARE`/`KEEP`, rótulos/loop labels,
numeração de linha, alocação de variáveis e a codificação de bytes de
cada plataforma (`.bmx`/`.p`/`.tap`) - está essencialmente completo,
validado byte a byte contra saída real do `badig.py`. Desde então
(Bloco 5, Fases 2-4, `v1.56.0`-`v1.60.0`, 2026-11-29), `STRIP_SPACES`/
`CAPITALIZE_ALL`, os 5 relatórios de depuração (`LABEL_REPORT`/
`LINE_REPORT`/`VARIABLE_REPORT`/`LEXER_REPORT`/`PARSER_REPORT`) e
`VERBOSE_LEVEL` também chegam de verdade na compilação - ver seção 6
abaixo. O sistema de **remtags** (configuração embutida no
código-fonte via `##BB:nome=valor`) chegou na `v1.74.0`, fechando o
último gap de fidelidade conhecido. `DignifieR` (conversão reversa) já
está disponível pras 3 plataformas (ver seção 6 abaixo); monitoramento
de erro em tempo real no emulador continua fora de escopo.

## 2. Requisitos

Guia completo de instalação em [`INSTALLATION.md`](INSTALLATION.md) —
resumo:

- **Nenhuma dependência de Python/venv/SkoolKit** para nenhum caminho
  do goBaDig (texto → BASIC numerado → binário/fita/snapshot) —
  diferente do projeto original. Os snapshots `.Z80`/`.SNA` do ZX
  Spectrum, em particular, são gerados nativamente em Go desde a
  `v2.0.0`, sem nenhuma dependência externa (ver seção 6 abaixo).
- Emuladores externos continuam sendo instalação manual do usuário, por
  plataforma (ver [`RESOURCES.md`](RESOURCES.md) para links, licenças e
  observações de cada um):
  - MSX: openMSX ou fMSX
  - ZX81: EightyOne (Windows), ZEsarUX ou sz81 (Linux)
  - ZX Spectrum: EightyOne (Windows), Spectaculator (Windows) ou ZEsarUX
- Formatos de mídia/fita/disco suportados hoje, por plataforma: MSX
  (`.BMX`, `.CAS`, `.DSK` — este último implementado em
  `internal/platforms/msx/dsk`); ZX81 (`.p`; `.81`/`.p81` continuam
  planejados); ZX Spectrum (`.TAP`, `.TZX`, `.Z80`, `.SNA` — os dois
  últimos só no modelo 48K; `.DSK` +3 continua planejado, baixa
  prioridade).

## 3. Download

A partir da release `v1.1.2`, os pacotes `.zip` (um por release,
nomeados `goBaDig-vX.Y.Z.zip`) estão disponíveis nos *Releases* do
repositório no GitHub. Cada pacote contém o executável, documentação
mínima e exemplos — pronto para extrair e rodar sem instalar nada além
dos emuladores externos (ver seção 2), quando a integração de
emulador existir. Ver `CHANGELOG.md` para a lista de versões
publicadas.

**`v1.2.0`** traz temas persistidos nas três interfaces (CLI/TUI/GUI),
a TUI redesenhada no visual retrô Turbo Vision/Norton Commander
(janelas com sombra, ícones Unicode) e o editor **WibEdit** integrado à
TUI (menu `Editor > Open`) — ver seções 5 e 9. **`v1.3.0`** começa o
motor de conversão propriamente dito (`internal/core`): ainda não há
nenhum comando de conversão de verdade disponível para o usuário final
— é só a base interna (tipos/interfaces) que os módulos MSX/ZX81/ZX
Spectrum vão usar (ver seção 6 e `OUTLINE.md`, Bloco 1). **`v1.4.0`**
porta o tokenizer MSX por completo (`internal/platforms/msx`); **`v1.5.0`**
porta `Description`/`Lexer` MSX (primeiro uso real do motor contra um
dialeto de verdade); **`v1.6.0`** porta `Parser` Pass 3/4 (alocação
de variáveis de 2 letras — primeira conversão Dignified→Classic de
verdade produzindo texto correto); **`v1.7.0`** porta `Parser` Pass 5
(`?`/`PRINT`, `THEN`/`GOTO`, atribuição composta, `TRUE`/`FALSE`,
Unicode); **`v1.8.0`** resolve labels (`{nome}`) e numera linhas —
primeiro programa com `GOTO`/label real compilando de ponta a ponta,
validado contra um exemplo real completo
(`badig/examples/msx/CGK173.dmx`); **`v1.9.0`** resolve loop labels
(`nome{ ... }` + `exit`); **`v1.10.0`** implementa `DEFINE` (macro de
texto com placeholder/valor padrão/chamadas aninhadas); **`v1.11.0`**
implementa `FUNC`/`RET` (função Dignified → `GOSUB` + troca de
variáveis); **`v1.12.0`** implementa `DECLARE` (reserva manual de
alias de variável); **`v1.13.0`** implementa `KEEP` (compilação
condicional via tags `#tag`); **`v1.14.0`** implementa `INCLUDE`
(mesclagem de outro arquivo Dignified); **`v1.15.0`** implementa um
`generate()` de verdade (espaçamento por palavra reservada + limite
de 256 caracteres por linha); **`v1.16.0`** implementa os
comentários exclusivos do Dignified (`##`, bloco de 3 cerquilhas,
bloco de duas aspas simples); **`v1.17.0`** implementa a fusão de
linha pelo separador clássico `:` (mantendo o próprio `:`, diferente
do `_` Dignified) + junção de strings adjacentes; **`v1.18.0`**
implementa o cabeçalho REM automático de 2 linhas e a expansão de
TAB pra espaços — fechando os dois últimos gaps conhecidos — **o
`CGK173.dmx` inteiro (891 linhas) agora bate byte a byte contra a
saída real do `badig.py` rodando em Python de verdade, sem nenhuma
diferença restante**; **`v1.19.0`** implementa o Pass 1 do separador
de chamada Dignified `_` fora do fim de linha (`_CLS` equivale a
`CALL CLS`; o nome logo depois do `_` fica fora da renomeação de
variável) — **com isso, todo o caminho textual Dignified→Classic
está fechado**; **`v1.20.0`** liga tudo isso ao tokenizer MSX Batoken
(`msx.CompileToBinary`) — **a primeira conversão Dignified→binário
`.bmx` de ponta a ponta de verdade, validada byte a byte contra o
`CGK173.dmx` inteiro tokenizado pelo `badig.py` real** — ainda sem
nenhum comando de conversão disponível pro usuário final (nenhuma das
três interfaces chama essa função ainda; ver seção 6). **`v1.21.0`**
começa o painel de configuração: `internal/options` cataloga as ~40
opções que o `badig.py` original expõe (numeração de linha, cabeçalho
REM, TAB, tokenizer, emulador — por dialeto) e `internal/config`
ganha o schema SQLite que as persiste; nas releases seguintes esse
painel ganhou comandos `SET`/`SETTINGS`/`DIALECT` no CLI (`v1.22.0`)
e os mesmos 4 painéis na TUI (`v1.23.0`) e na GUI (`v1.24.0`); a
`v1.25.0` corrigiu um bug de cor no menu suspenso da TUI; a `v1.26.0`
portou a biblioteca `.DSK` (MSX-DOS/FAT12,
`internal/platforms/msx/dsk`) usada pelo futuro gerenciador de
arquivos. **`v1.27.0`** finalmente liga tudo isso a um comando real
pro usuário: `goBaDig <arquivo.dmx>` no CLI (ou `compile
<arquivo.dmx>` no console `--cli`) converte um arquivo MSX Dignified
de verdade, gerando `.amx` e `.bmx`. **`v1.28.0`** fecha o ciclo:
`goBaDig --execute <arquivo.dmx>` (ou `execute <arquivo.dmx>` no
console) compila, empacota o resultado num disco `.dsk` de teste
(`AUTOEXEC.BAS`, roda sozinho) e abre no openMSX — editar→compilar→
testar num emulador real, tudo via CLI — ver seção 6 pro
detalhamento. TUI e GUI ainda não chamam nenhum desses comandos.
**`v1.29.0`** começa o módulo **ZX81**: só o tokenizer por enquanto
(`internal/platforms/zx81`, texto Classic ASCII já numerado →
imagem `.p` completa) — nenhum arquivo `.dzx` ZX81 compila ainda
(falta o Description/Lexer/Parser do dialeto). **`v1.30.0`** porta o
`Description`/`Lexer` do dialeto (vocabulário clássico, 1 letra de
variável, escape hex `\{XX}`). **`v1.31.0`** porta o `Parser`
(alocação de 1 letra, `PRINT AT`, `LET` implícito) — o primeiro
arquivo `.dzx` ZX81 real já compila de ponta a ponta. **`v1.32.0`**
valida isso contra 2 programas ZX81 reais já existentes no projeto,
byte a byte contra o `badig.py` original. **`v1.33.0`** generaliza os
comandos `compile`/`execute` (até aqui hard-coded pro MSX) pra
escolher o dialeto pela extensão do arquivo — `goBaDig programa.dzx`
e `goBaDig --execute programa.dzx` já funcionam de verdade, abrindo
no EightyOne. Ciclo ZX81 completo via CLI, igual ao MSX — ver seção 6
pro detalhamento. **`v1.34.0`** começa o módulo **ZX Spectrum**: só o
tokenizer por enquanto (`internal/platforms/zxspectrum`, texto
Classic ASCII já numerado → bytes tokenizados, mais empacotamento
`.tap`/`.tzx`) — nenhum arquivo `.dzs` Spectrum compila ainda (falta
o Description/Lexer/Parser do dialeto). **`v1.35.0`** porta o
`Description`/`Lexer` do dialeto (vocabulário clássico, `GO TO`/
`GO SUB` com espaço variável, apóstrofo como separador real de
`PRINT`). **`v1.36.0`** porta o `Parser` — o primeiro arquivo `.dzs`
real já compila de ponta a ponta (Lex→Parse→Generate).
**`v1.37.0`** valida isso contra os 9 exemplos reais já existentes no
projeto, byte a byte (texto E `.tap` tokenizado) contra o `badig.py`
original. **`v1.38.0`** generaliza os comandos `compile`/`execute`
(já existentes pro MSX/ZX81) pra escolher também o Spectrum pela
extensão do arquivo — `goBaDig programa.dzs` e `goBaDig --execute
programa.dzs` já funcionam de verdade, abrindo no EightyOne. Ciclo ZX
Spectrum completo via CLI, igual MSX e ZX81 — ver seção 6 pro
detalhamento. **`v1.41.0`** traz o **gerenciador de arquivos de dois
painéis** na TUI (menu `Files > Open`), com navegação local, compilar/
executar direto de um painel e criação/listagem de projetos — ver
seções 5 e 6. **`v1.42.0`** consolida esse menu em **`File > File
Manager`** e faz dele o centro de controle do programa: criar arquivo
(`F3`) e criar projeto (`Ctrl+N`, agora sempre com um `main<ext>`
inicial) abrem direto no editor, e arquivos de interesse (fonte,
listagem clássica, artefato compilado) ganham cor e ícone próprios.
**`v1.46.0`** traz **destaque de sintaxe** pro WibEdit, pros três
dialetos — ver seção 5 abaixo. **`v1.47.0`** acrescenta **autocomplete
por prefixo** no WibEdit, reusando as mesmas tabelas de palavra-chave/
função do destaque de sintaxe. **`v1.48.0`** traz o motor de **"man"/
referência** (`--man`/console `man`, e um visualizador novo dentro do
WibEdit) — ver seção 5 abaixo e a seção 9. **`v1.49.0`** traz o
**dicionário completo de BASIC do MSX** (181 verbetes) e a ajuda
contextual `Shift+F1` no WibEdit — ver seção 5 abaixo. **`v1.50.0`**
traz **suporte ao compilador Assembly ASMSX** dentro de projetos MSX
BASIC (`compile arquivo.asm`, opção `ASMSX_PATH`, manual embutido) —
ver seção 6 abaixo. **`v1.51.0`** liga esse `.bin` de volta ao BASIC
com a macro **`[INCBLOAD]`** (`BLOAD`+`DEFUSR` automáticos, endereço
descoberto a partir do `.asm`) — ver seção 6 abaixo. **`v1.52.0`**
traz **destaque de sintaxe para `.asm`** no WibEdit (Z80/asMSX,
inclusive os endereços predefinidos da BIOS/área de sistema) e liga o
manual do asMSX direto no `Shift+F1` — ver seções 5 e 9. **`v1.53.0`**
completa as 3 pontes Assembly→BASIC do MSXIDE: **`[INCDATA]`** (bytes
embutidos via `DATA`/`READ`/`POKE`, sem `.bin` externo) e **`incfile`**
(gera um `.inc` reusável por outro `.asm`) — ver seção 6 abaixo.
**`v1.54.0`** inicia o Bloco 5 (parser de argumentos real): as opções
`INITIAL_LINE`/`LINE_INCREMENT`/`TAB_SIZE`/`REM_HEADER`/
`TRANSLATE_UNICODE`/`CONVERT_PRINT`/`STRIP_THEN_GOTO` já têm efeito
real na compilação em toda interface, e `goBaDig <arquivo>` ganha
flags pra sobrescrever qualquer uma delas por uma única chamada — ver
seção 6 abaixo.

## 4. Compilar a partir do código-fonte

```console
git clone <url-do-repositorio>
cd goBaDig
go build ./cmd/goBaDig
```

Requer Go 1.21+ e, para a GUI (Fyne), um compilador C (CGO habilitado —
no Windows, MinGW-w64 funciona). A TUI (`tview`/`tcell`) não precisa de CGO.

### Build automatizado (`build.ps1`)

No Windows, `build.ps1` (raiz do repositório) automatiza todo o processo
de release local: baixa as dependências (`go mod download`), roda
`go vet`/`go test`, compila e monta o pacote completo em
`dist/goBaDig-vX.Y.Z/` + o zip `dist/goBaDig-vX.Y.Z.zip`, com a versão
lida direto de `internal/version/version.go` (não precisa editar o
script a cada release).

```powershell
.\build.ps1                       # build completo (deps + testes + pacote)
.\build.ps1 -SkipTests            # pula go vet/go test
.\build.ps1 -SkipDownload         # pula go mod download (rebuild offline)
```

Ele **não** cria tag Git nem release no GitHub — isso continua sendo um
passo manual/deliberado (ver histórico em `docs/releases/`).

## 5. Executar

```console
goBaDig                        # banner curto (não entra no console)
goBaDig --help                 # lista de opções
goBaDig --version              # versão (bloco/feature) e sai
goBaDig --man                  # índice da referência estilo "man"
goBaDig --man compile          # referência de um tópico específico
goBaDig --tui                  # abre a interface de terminal
goBaDig --gui                  # abre a interface gráfica (Fyne)
goBaDig --cli                  # abre o console interativo (prompt "goBaDig>")
```

No modo `--cli`, o prompt aceita `help`, `man [tópico]`, `about`,
`version`, `theme [nome]`, `set <opção> [valor]`, `settings`,
`projectset <projeto> <opção> [valor]`, `projectclear <projeto>
<opção>`, `projectsettings <projeto>`, `dialect [nome]` e
`exit`/`quit` (ou `Ctrl-D` para sair) — os comandos
não diferenciam maiúsculas de minúsculas (`SET` funciona igual a
`set`). `man` sem tópico lista os disponíveis; `man compile` (por
exemplo) mostra a referência daquele comando — mesmo conteúdo de
`--man [tópico]` na linha de comando. `theme` sem
argumento mostra o tema ativo e a lista; por exemplo, `theme dracula`
ou `theme Solarized Light` troca o tema persistido para o console. Em um
terminal interativo, `Tab` completa comandos, temas, dialetos e
tópicos de `man`; pressione `Tab` novamente para listar as
alternativas (por exemplo, depois de `theme `). A cor do prompt
acompanha o tema selecionado.

`set <opção>` mostra o valor atual de uma das opções de configuração
do catálogo (lista completa em `OUTLINE.md`, Bloco 1/Fase 4);
`set <opção> <valor>` muda e grava
no SQLite local (ex.: `set INITIAL_LINE 1`). `settings` lista todas
as opções de Basic Dignified mais as do dialeto atual da sessão
(`dialect` sozinho mostra o dialeto atual e os disponíveis;
`dialect zx81` troca pra ZX81 — o padrão é MSX). Opções de Basic
Dignified (compartilhadas, ex. `INITIAL_LINE`/`REM_HEADER`) são
resolvidas sem precisar trocar de dialeto; uma opção específica de
dialeto (ex. `TOKENIZE`, que existe em MSX/ZX81/ZX Spectrum com
defaults diferentes) usa o dialeto atual da sessão. Desde a `v1.54.0`,
`INITIAL_LINE`/`LINE_INCREMENT`/`TAB_SIZE`/`REM_HEADER` (comuns, as 3
plataformas) e `TRANSLATE_UNICODE`/`CONVERT_PRINT`/`STRIP_THEN_GOTO`
(MSX - `TRANSLATE_UNICODE` é comum no catálogo, mas só tem efeito no
MSX por enquanto) já são lidos de verdade por `compile`/`goBaDig
<arquivo>`, em toda interface — ver "6. Converter um programa
Dignified" abaixo. Desde a `v1.56.0`, `STRIP_SPACES`/`CAPITALIZE_ALL`
(comuns, as 3 plataformas) também. Desde a `v1.57.0`,
`VARIABLE_REPORT`/`LINE_REPORT` e `PRINT_REPORTS_TO_CONSOLE` também —
gravam `<base>_variables.txt`/`<base>_lines.txt` junto do arquivo
convertido (ou imprimem no console). Desde a `v1.58.0`,
`LEXER_REPORT`/`PARSER_REPORT` também — gravam `<base>_lexer.txt`/
`<base>_parser.txt` (dump bruto de cada token, pra depuração). Desde
a `v1.59.0`, `LABEL_REPORT` também — fecha os "5 relatórios" do
BADIG original: anota cada linha gerada com o label/função que ela
declara ou referencia, direto na própria linha (não um arquivo
separado). Desde a `v1.60.0`, `VERBOSE_LEVEL` também — **fecha o
Bloco 5 por completo**: controla o nível de detalhe das mensagens de
conversão (0 silencioso a 5 detalhado, default 3), tanto a cascata de
progresso quanto os 5 avisos não-fatais do `DECLARE` (nível 2, nunca
impressos antes). Com o default de fábrica, toda compilação passa a
mostrar 2 linhas de progresso que antes não apareciam.

Desde a `v1.62.0`, qualquer uma dessas opções pode ter um **valor
diferente por projeto** (um projeto salvo com `Ctrl+N` no gerenciador
de arquivos da TUI, ou `set`/`projectset` no console): `projectset
<projeto> <opção> [valor]` mostra/grava o override daquele projeto
("herdado do global" quando não há override próprio); `projectclear
<projeto> <opção>` remove o override; `projectsettings <projeto>`
lista só os overrides reais. Compilar um arquivo que esteja dentro da
pasta de um projeto salvo já usa os overrides dele automaticamente, em
qualquer interface (CLI/console/TUI) — não precisa escolher o projeto
na hora de compilar. Na TUI, cada painel de `Setup` (ver abaixo) ganha
um dropdown "Projeto" pra editar o mesmo override visualmente.

Na TUI, o menu **`Editor > Open`** abre o editor de texto/código
**WibEdit** (estilo WordStar/Norton Editor 2, portado do projeto
`wibworks` do mesmo autor) como uma tela cheia dentro da própria TUI —
não é um programa separado. É a base sobre a qual a futura IDE do
goBaDig será construída. Desde a `v1.46.0`, abrir um arquivo
`.dmx`/`.amx` (MSX), `.dzx`/`.azx` (ZX81) ou `.dzs`/`.azs` (ZX
Spectrum) já vem com **destaque de sintaxe** próprio daquele dialeto
— palavras-chave, funções, comentários, strings, números e labels
(`{nome}`) cada um com sua própria cor; qualquer outro arquivo abre
sem destaque, como texto comum. Desde a `v1.52.0`, um arquivo `.asm`
(Z80/asMSX, ver "Compilando Assembly com ASMSX" acima) também ganha
destaque próprio: mnemônicos e registradores Z80, diretivas do asMSX
(com ou sem o `.` opcional - `.ORG`/`ORG`), rótulos (`nome:`, incluindo
os locais `.nome:`/`@@nome:`), comentários nas cinco formas que o
asMSX aceita (`;`, `//`, `--`, `/* */`, `{ }`) e números nas quatro
convenções numéricas da seção 2.3.1 do manual do asMSX (`0x1A`, `$1A`,
`1Ah`, binário/octal com sufixo `b`/`o`) — e, numa cor própria,
separada das demais, os **endereços predefinidos da BIOS e da área de
sistema** que o asMSX resolve sozinho com as diretivas `.BIOS`/
`.BIOSVARS` (`CHPUT`, `HIMEM` etc. — ver "Sistema de ajuda" abaixo).
Desde a `v1.47.0`, o WibEdit também
tem **autocomplete por prefixo**: ao digitar 3+ letras que combinem
com uma palavra-chave/função do dialeto do arquivo aberto, uma lista
de sugestões aparece ancorada no cursor; `Tab`/`Enter` completa,
`Up`/`Down` navega entre as opções, `Esc` fecha sem completar (ou
digitar um espaço/pontuação, que sai da palavra e fecha a lista
sozinha). Para MSX, as sugestões agora vêm do **dicionário completo
de BASIC do MSX** (desde a `v1.49.0`, 181 verbetes — ver abaixo), com
as tabelas de palavra-chave/função como reforço; ZX81 e ZX Spectrum
continuam só nas tabelas de sintaxe. Desde a
`v1.48.0`, o menu **`Manual`** (tecla `M`) abre um visualizador em
tela cheia da referência do goBaDig (a mesma de `--man`/`man`, ver
seção 9): `Up`/`Down`/`PgUp`/`PgDn`/`Home`/`End` rolam, `Enter` numa
linha do índice abre aquele tópico, `Esc` volta um nível ou fecha o
visualizador.

Desde a `v1.49.0`, o WibEdit também traz o **dicionário completo de
BASIC do MSX** (as 181 palavras reservadas do livro "Linguagem BASIC
MSX" + extensão MSX2+/FM) e **ajuda sensível ao contexto**: com um
arquivo MSX aberto, `Shift+F1` abre a página do dicionário para a
palavra sob o cursor diretamente no visualizador acima (`?` é
reconhecido como o atalho clássico para `PRINT`); uma palavra fora do
dicionário mostra um aviso em vez de abrir qualquer coisa. Em ZX81/ZX
Spectrum (sem dicionário equivalente), `Shift+F1` cai no índice geral
do manual em vez de não fazer nada.

Desde a `v1.52.0`, `Shift+F1` também funciona com um arquivo `.asm`
aberto: sobre um nome predefinido da BIOS/área de sistema (`CHPUT`,
`HIMEM` etc.), abre direto a página daquele endereço; em qualquer
outra palavra, abre o **manual completo do asMSX** (`--man asmsx`)
diretamente, em vez do índice geral — o atalho que coloca o manual do
compilador a uma tecla de distância de quem está editando o `.asm`.

Na TUI, o menu **`File > File Manager`** (desde a `v1.41.0`, menu
consolidado na `v1.42.0` - era um menu `Files` separado) abre o
**gerenciador de arquivos de dois painéis**, estilo Norton Commander
e, desde a `v1.42.0`, pensado como o **centro de controle do
programa**: dá pra criar, editar, compilar e executar um programa
inteiro sem sair dele. Navegação local e os atalhos (mostrados na
própria barra de status): `Tab` troca o painel ativo; `Enter`/
`Backspace` entra/sai de um diretório; `Insert` **marca/desmarca**
(estilo Norton Commander) o arquivo selecionado pra uma operação em
lote - desde a `v1.63.0`, `F2` **compila** todos os arquivos marcados
de uma vez (um por um, sem parar no primeiro erro) e abre uma janela
com o log combinado do resultado de cada um; sem nenhum marcado,
continua compilando só o arquivo selecionado (mesmo dispatch por
extensão do CLI, comportamento de sempre). `F3` cria um
**arquivo** vazio no painel ativo (a extensão escolhe o dialeto) e já
abre no WibEdit; `F4` abre o arquivo selecionado no WibEdit; `F5`
copia e `F6` move pro painel oposto, os dois já valendo pra arquivo OU
**diretório inteiro** (cópia de diretório recursiva desde a
`v1.64.0` - antes só movia; `F6` pede confirmação, `F5` não, por não
mexer no original; uma cópia de diretório é recusada, sem sobrescrever
nada, se já existir algo com aquele nome no destino); `F7` cria um
diretório; `F8` apaga um arquivo ou
diretório vazio (também com confirmação); `F9` **executa** no
emulador padrão daquela plataforma; `Ctrl+N` cria um **projeto** novo
(nome, pasta pai - criada se não existir -, dialeto; o projeto ganha
sua própria subpasta dentro dela, nomeada igual o projeto, pra manter
os arquivos organizados; já gera `main<ext>` -
`main.dmx`/`main.dzx`/`main.dzs` - e abre no editor; desde a `v1.72.1`
esse arquivo inicial não é mais vazio, é um programa mínimo de verdade
por dialeto) e `Ctrl+P` lista os projetos já salvos, pulando o painel
ativo direto pra pasta escolhida - desde a `v1.72.1`, escolher um
projeto cuja pasta não existe mais a recria no mesmo lugar (ou, se
nem isso for possível, pede uma nova raiz de projetos e recria ali
todo projeto da lista com a pasta ausente, não só o escolhido).
`Esc`/`F10` fecha o gerenciador e volta pro desktop.
Operações de arquivo são só locais nesta versão (nenhuma integração
com um `.DSK` montado ainda).

Arquivos de interesse ganham cor forte e um ícone próprio no painel,
pra reconhecer de relance qual é qual: fonte BADIG Dignified
(`.dmx`/`.dzx`/`.dzs`, ícone `◆`), listagem ASCII clássica
(`.amx`/`.azx`/`.azs`, ícone `≡`), artefato compilado ou empacotado
pronto pra rodar num emulador (`.bmx`/`.p`/`.tap`/`.tzx`/`.dsk`, ícone
`▣`).

Na TUI, há um **desktop clássico inspirado no Turbo Pascal 6, QuickBasic
e Norton Editor 2.0**: fundo azul, barra de título, menu suspenso,
espaço de trabalho e barra de status. `Setup > Install` abre uma janela
central com um campo dropdown para o tema, a descrição correspondente e
os botões `Apply` e `Cancel`. As setas navegam os menus e campos; Enter
abre/seleciona e Esc fecha/cancela. Os seis temas são independentes dos
temas da GUI e a seleção é aplicada na hora e persistida em SQLite.

O menu `Setup` também tem 4 itens de configuração (desde a `v1.23.0`):
**Basic Dignified**, **MSX**, **ZX81** e **ZX Spectrum** — cada um
abre um formulário com todas as opções daquela categoria (as mesmas
do comando `set` do CLI, ver seção 5 acima): checkbox para opção
verdadeiro/falso, lista suspensa para opção de escolha fixa, campo
numérico ou de texto livre para o resto, com os valores atuais já
preenchidos. `Apply` valida e grava no mesmo SQLite do tema; `Cancel`
ou `Esc` descarta sem gravar nada. Desde a `v1.62.0`, quando existe
pelo menos um projeto salvo daquela categoria (`Ctrl+N` no
gerenciador de arquivos), o formulário ganha um dropdown **"Projeto"**
no topo: trocar pra um projeto mostra os valores EFETIVOS daquele
projeto (o próprio override, se tiver um, senão o valor global
herdado); `Apply` grava como override só daquele projeto; um botão
**"Reverter"** (só aparece com um projeto selecionado) limpa todos os
overrides da categoria pra ele de uma vez, voltando a herdar do
global. Sem nenhum projeto salvo pra aquela categoria, o formulário
continua idêntico a antes - sem o dropdown. Desde a `v1.54.0`, as opções
`INITIAL_LINE`/`LINE_INCREMENT`/`TAB_SIZE`/`REM_HEADER`/
`TRANSLATE_UNICODE` (comuns) e `CONVERT_PRINT`/`STRIP_THEN_GOTO` (MSX)
já são lidas de verdade por um comando de conversão real - ver "6.
Converter um programa Dignified"; as demais ainda não.
Navegação: setas ou `Alt+letra` movem/abrem o menu, `Enter` confirma,
`Esc` fecha o menu suspenso. A GUI mostra uma janela com o mesmo menu
`File > Exit` / `Help > About` (nativo Fyne) e `Setup > Install`, onde
é possível escolher entre seis temas inspirados em VS Code Dark, Dracula,
Monokai, Nord, Solarized Light e Gruvbox Dark. A escolha da GUI também é
aplicada na hora e persistida em SQLite no diretório de configuração do
usuário.

### O gerenciador de arquivos (GUI, desde a `v1.71.0`)

A janela principal da GUI mostra, desde a `v1.71.0`, um gerenciador de
arquivos de duas colunas - o primeiro comando real do Bloco 7, mesma
função de "centro de controle" que o equivalente da TUI já tem (ver
acima). Clique simples seleciona uma linha (fica destacada); clique
duplo numa pasta (ou em `..`) navega pra dentro dela. A barra de
botões abaixo das colunas tem **Abrir** (equivalente ao duplo clique,
útil sem mouse), **Subir**, **Compilar**, **Executar**, **Copiar →**
(copia o item selecionado pra pasta aberta na OUTRA coluna), **Mover
→** (idem, com confirmação), **Nova pasta** e **Apagar** (com
confirmação). Compilar/Executar chamam exatamente a mesma conversão
usada em todo o resto do programa (CLI, console, TUI) - mesmos
dialetos, mesmos relatórios, mesmo comportamento. Desde a `v1.77.0`, um
erro de compilação que aponta uma linha abre uma janela com o texto
completo do erro (a linha do código e um `^` sob a coluna, como no
original) e o botão **Abrir no editor**, que abre aquele arquivo com o
cursor e o destaque na linha do erro; a barra de status mostra só o
resumo ("erro em main.dmx, linha 7, coluna 9: ...").

**Marcar** (desde a `v1.72.0`) tageia o arquivo selecionado (ícone
`✓`, texto em negrito) e avança a seleção pra linha seguinte -
equivalente ao `Insert` da TUI. Com um ou mais arquivos marcados,
**Compilar** passa a compilar todos de uma vez (equivalente ao `F2`
da TUI em modo lote), mostrando o resultado de cada arquivo numa
janela com rolagem em vez da barra de status (que só cabe uma
mensagem); as marcas são limpas ao final do lote.

Uma segunda fileira de botões, também desde a `v1.72.0`: **Novo
Projeto** (equivalente ao `Ctrl+N` da TUI) pede nome, pasta-pai
(pré-preenchida com a pasta aberta na coluna ativa) e dialeto (MSX/
ZX81/ZX Spectrum); cria uma subpasta com esse nome dentro da
pasta-pai, um arquivo inicial `main` com a extensão do dialeto
escolhido, e salva o projeto no mesmo catálogo SQLite que a TUI usa.
**Projetos** (equivalente ao `Ctrl+P` da TUI) lista os projetos
salvos; escolher um navega a coluna ativa direto pra sua pasta.
Desde a `v1.72.1`, essa fileira também tem **Novo arquivo**
(equivalente ao `F3` da TUI): pede um nome, cria um arquivo vazio na
pasta aberta na coluna ativa e já abre no editor; **Abrir**/duplo
clique num arquivo (não numa pasta) também abre no editor.

Desde a `v1.72.1`, o arquivo inicial de **Novo Projeto** (GUI e TUI)
não é mais vazio: é um programa mínimo de verdade por dialeto - limpa
a tela, escreve `HELLO WORLD` e espera uma tecla ser pressionada -
verificado compilando cada um (`internal/dialect.StarterProgram`).
Também desde a `v1.72.1`, escolher em **Projetos**/`Ctrl+P` um projeto
cuja pasta não existe mais (apagada, movida, ou numa unidade que não
está mais acessível) não falha mais em silêncio: a pasta é recriada no
mesmo lugar, com o mesmo arquivo inicial de um projeto novo; se nem
isso for possível (a unidade/caminho original realmente não existe
mais), é pedida uma nova raiz de projetos, e **todo** projeto da lista
que estiver com a pasta ausente é recriado ali de uma vez.

### O editor da GUI (desde a `v1.73.0`)

Abrir um arquivo no gerenciador da GUI - **Abrir**/duplo clique num
arquivo, **Novo arquivo** ou o arquivo inicial de **Novo Projeto** -
troca o conteudo da janela para o **WibEdit da GUI**: mesmo editor da
TUI (mesmas teclas, mesmo modelo de documento), numa versao propria
pra Fyne (`internal/editor/gui_*.go`). `Salvar` grava o arquivo;
`Compilar` salva e compila (mesmo pipeline do resto do programa); se o
compilador acusa um erro que aponta uma linha do arquivo (um `FUNC` sem
`RET`, uma variável inválida, um label inexistente...), o cursor vai
direto pra ela (e pra coluna), a linha ganha um fundo avermelhado até a
próxima edição e a barra de mensagem mostra "erro na linha N, coluna M:
mensagem" (um erro dentro de um arquivo incluído por `INCLUDE` nomeia
esse arquivo; falhas sem posição - ferramenta externa ausente, erro do
`msxbas2rom` - aparecem como texto). `Executar` salva, compila e abre
o resultado no emulador; a lista ao lado do botão escolhe o emulador
(openMSX/fMSX/blueMSX+ no MSX, EightyOne/ZEsarUX no ZX81 e Spectrum - o
primeiro é o padrão) e some em arquivos sem emulador, como um `.asm`.
`Voltar` fecha o editor e volta pro gerenciador de arquivos (pede
confirmacao se ha alteracoes nao salvas).

Teclas de edicao basica sao as mesmas da TUI: setas, `Home`/`End`,
`PgUp`/`PgDn`, `Ctrl`+setas (pula palavra/paragrafo), `Backspace`/
`Delete`, `Ctrl-W`/`Alt-W` (apaga palavra), `Ctrl-L`/`Alt-L` (apaga ate
o inicio/fim da linha), `Alt-K` (apaga linha), `Ctrl-U` (desfaz a
ultima exclusao), `Ctrl-A`/`Alt-A` (inverte maiusculas/minusculas),
`Tab`/`Shift+Tab` (indenta/remove indentacao), `Insert` (alterna
insercao/sobrescrita). Destaque de sintaxe por dialeto (palavras-
chave, funcoes, comentarios, strings, numeros, labels) e o mesmo da
TUI. Diferente da TUI, a quebra de linha automatica fica sempre ligada
(uma janela da GUI e normalmente bem mais larga que as 79/80 colunas
de um terminal).

Desde a `v1.73.0` (Fase 2 de um plano de 5), busca/substituir e
operacoes de bloco tambem funcionam, pelas mesmas teclas da TUI:
`Ctrl-F` busca texto (com opcao de maiusculas/minusculas e direcao),
`Ctrl-R` busca e **substitui todas** as ocorrencias de uma vez (sem o
dialogo de confirmar cada uma que a TUI tem), `Alt-C`/`Ctrl-C`
continuam a busca pra frente/tras, `Ctrl-]` salta pro parenteses/
colchete/chave correspondente. O bloco marcado e a ocorrencia
encontrada numa busca ganham uma cor de destaque no texto. Desde a
`v1.73.1`, Bloco e Busca sao menus de verdade na barra de menu da
janela (em cascata, entre File e Setup, visiveis so com o editor
aberto) em vez de um botao que abria uma lista num dialogo - os
comandos de bloco (marcar, copiar, mover, apagar, indentar, exportar
pra arquivo), que nao tem tecla propria nem na TUI (so o menu `F3`),
ficam no menu **Bloco**; os de busca, no menu **Busca** (ao lado das
mesmas teclas acima).

Tambem desde a `v1.73.1` (Fase 3), digitar duas ou mais letras de uma
palavra-chave ou funcao do dialeto ativo abre um popup de autocomplete
- `Tab`/`Enter` confirma a sugestao selecionada, `Up`/`Down` navega
entre as sugestoes, `Esc` fecha o popup sem mudar o texto - as mesmas
teclas do autocomplete da TUI.

Desde a `v1.75.0` (Fase 4), o menu **Imprimir** (entre Busca e Setup)
traz os mesmos comandos do menu `F6` da TUI, gerando exatamente o mesmo
fluxo de impressao: **Print** (documento inteiro) e **Print Block** (so
o bloco marcado) mandam o texto pra impressora padrao do sistema
(spooler do Windows, `lp`/`lpr` no Linux/macOS) respeitando margens e
tamanho de pagina; **Eject page** manda um formfeed; **Setup...** abre
a configuracao de impressao (margem superior e esquerda, linhas por
pagina, quebra de pagina entre paginas e paginas ejetadas no fim -
mesmos limites da TUI: margens 0-10000, pagina 1-10000, 0-2 paginas
finais; um valor invalido nao altera nada); **Export PDF...** gera um
PDF do documento inteiro com a mesma configuracao (sugere
`<arquivo>.pdf` ao lado do fonte, pede confirmacao antes de
substituir um arquivo existente e nunca grava sobre o proprio
documento). O resultado de cada comando aparece na linha de mensagem
do editor.

Desde a `v1.76.0` (Fase 5, a ultima do plano), o editor da GUI tem
tambem:

- **Manual** (menu **Ver > Abrir manual...** ou `F1`): abre o manual do
  goBaDig (`--man`: comandos, dicionario MSX BASIC, referencia do
  MSXBAS2ROM, enderecos da BIOS do asMSX) numa **janela propria**, pra
  ficar aberto ao lado do texto. Nas paginas de indice, clicar numa
  linha abre o topico (o **Voltar** da janela, `Backspace` ou `Esc`
  voltam; `Esc` na primeira pagina fecha a janela). `Shift+F1` sobre uma
  palavra abre a entrada dela: no MSX, o dicionario MSX BASIC - ou, num
  `.dmx` com `##BB:BAS2ROM=true`, a referencia do MSXBAS2ROM -; num
  `.asm`, o simbolo da BIOS ou o manual do asMSX; nos outros dialetos,
  o indice geral. E a mesma busca da TUI (`helpPageForWord`).
- **Outline** (**Ver > Outline display**): lista as linhas nao vazias do
  documento; diferente da TUI (que so mostra e volta), escolher uma
  linha **leva o cursor ate ela**.
- **Information display** (**Ver > Information display**): arquivo,
  pasta, tamanho, linhas/palavras/caracteres, cursor, data de
  modificacao, espaco livre e o caractere sob o cursor.
- **Segunda janela** (menu **Janela**): **2nd window...** abre um
  arquivo numa segunda janela, **abaixo** da primeira (divisao
  vertical; com duas janelas abertas, o mesmo comando alterna entre
  elas, e clicar numa janela a ativa). Cada janela tem seu arquivo e
  seu indicador de alteracao (a barra de status mostra
  `[janela 1/2]`); **Salvar** e **Compilar** valem pra janela ativa e
  **Voltar** pergunta se qualquer uma das duas tem alteracoes.
  **Close window** fecha a ativa (confirmando se nao salva) e
  **Move divider up/down** muda a divisao em passos de 5% (20% a 80%).
  **Busca > Window Differences** leva o cursor das duas janelas ao
  proximo ponto em que os textos diferem, marcando-o nas duas.

A GUI ja tem agora todas as fases planejadas do editor (edicao, busca/
bloco, autocomplete, impressao/PDF e manual/outline/janelas).

### O agente de IA (menu `Agent`, TUI, desde a `v1.68.0`)

Na TUI, entre os menus `Editor` e `Setup`, o menu **`Agent > Open`**
abre uma janela de chat de página cheia: digite um pedido e um modelo
de IA responde, podendo listar, ler e - com sua aprovação explícita -
criar ou alterar arquivos do projeto. Leitura e listagem de arquivos
encadeiam livremente (o agente pode ler vários arquivos antes de
responder, sem perguntar a cada um); toda escrita (criar um arquivo
novo ou substituir o conteúdo de um existente) sempre abre uma janela
mostrando o conteúdo proposto (e o atual, se já existir) com botões
`Aprovar`/`Rejeitar` - nada é gravado no disco sem essa confirmação.

`Alt+P` (de qualquer lugar dentro do painel) abre a escolha do
provedor de IA (**Venice AI**, **Claude** ou **Gemini**, desde a
`v1.70.0`) e, em seguida, sua configuração: chave de API e modelo.
Para a Venice, um botão `Buscar Modelos` consulta o provedor e deixa
escolher de uma lista em vez de digitar o ID do modelo de memória;
para o Claude e o Gemini, o campo de modelo já vem preenchido com um
padrão sugerido (`claude-opus-5-5`/`gemini-4-carbon`), sem busca via
API (lista de modelos curta e conhecida em ambos, não compensa a tela
de busca). `Alt+R` troca a raiz a partir da qual o agente pode
listar/ler/escrever (por padrão, o diretório de onde o goBaDig foi
iniciado) - trocar a raiz reinicia a conversa. `Esc`/`F10` fecha o
painel e volta pro desktop.

Provedores suportados hoje: **Venice AI**, **Claude** e **Gemini** -
os 3 planejados desde a `v1.68.0`. ChatGPT fica fora de escopo por
ora (seria trivial de adicionar depois, mesmo formato OpenAI-
compatível da Venice); Copilot não tem API pública viável pra um
cliente terceiro. Conversa e histórico não são persistidos entre
sessões - fecham junto com o painel.

O menu `Setup` da GUI também tem os mesmos 4 itens de configuração da
TUI (desde a `v1.24.0`): **Basic Dignified**, **MSX**, **ZX81** e
**ZX Spectrum** — cada um abre um formulário com as opções daquela
categoria (checkbox/lista suspensa/campo de texto conforme o tipo),
valores atuais já preenchidos, botões `Apply`/`Cancel`. Campos
numéricos validam em tempo real e o `Apply` recusa um valor fora do
intervalo permitido. Desde a `v1.77.0` o painel tem também o **escopo
de projeto** da TUI: com ao menos um projeto salvo (os do mesmo
dialeto, ou todos no painel Basic Dignified), uma lista **"Projeto"**
no topo troca o painel entre os valores globais e os de um projeto - que
mostra os valores efetivos (o override do projeto, ou o global herdado)
e grava só como override dele; **Reverter** limpa os overrides do
projeto e volta a herdar os globais. O ciclo completo de conversão
(compilar e testar num emulador real) funciona pelo CLI, pelo console
(`compile`/`execute`, ver seção 6), pela TUI (`F2`/`F9` no gerenciador
de arquivos) e pela GUI (botões **Compilar**/**Executar**, no
gerenciador de arquivos e no editor). Os valores configurados nos
painéis valem em `compile`/`goBaDig <arquivo>`/`F2`/**Compilar**; o
`execute`/**Executar** ignora as opções persistidas (usa os defaults).

## 6. Converter um programa Dignified

**Ciclo completo funciona de verdade pro MSX desde a `v1.28.0` e pro
ZX81 desde a `v1.33.0`, pelo CLI e, desde a `v1.41.0`, também pelo
gerenciador de arquivos da TUI** (e, na GUI, pelos botões **Compilar**/
**Executar** do gerenciador de arquivos e do editor - ver seção 5). Histórico de como
o motor chegou até aqui: a partir da `v1.3.0` existe um primeiro
núcleo do motor em Go (`internal/core`), a
partir da `v1.4.0` o tokenizer MSX (`internal/platforms/msx`) já
converte texto Classic ASCII numerado em binário `.bmx`, e a partir da
`v1.5.0` o `Description`/`Lexer` MSX já classificam texto Dignified
real em tokens, a partir da `v1.6.0` o `Parser` MSX já aloca
variáveis de 2 letras e gera texto Classic de verdade pra isso
(`counter=0` → `zz = 0`), a partir da `v1.7.0` as conversões finais
do Pass 5 também funcionam (`x+=5` → `x = x + 5`,
`TRUE`/`FALSE` → `-1`/`0`, etc.), a partir da `v1.8.0` labels
(`{nome}`) resolvem pra números de linha de verdade (`goto {dest}` →
`goto 20`), a partir da `v1.9.0` loop labels também (`nome{ ... }`
vira um `GOTO` implícito de volta, `exit` salta pra fora), e a partir
da `v1.10.0` `DEFINE` expande macros de texto (`[nome](arg)` →
conteúdo registrado, com placeholder/valor padrão), a partir da
`v1.11.0` `FUNC`/`RET` também (`.func(5)` → `param=5:gosub <linha>`),
a partir da `v1.12.0` `DECLARE` reserva alias manual de variável
(`declare x:ab` → `x` sempre vira `ab`), a partir da `v1.13.0` `KEEP`
compila condicionalmente blocos marcados com `#tag` (sem `keep #a`
declarado, um bloco `#a...#a` some; com `keep #a`, fica), a partir da
`v1.14.0` `INCLUDE` mescla outro arquivo Dignified no meio do stream
(caminho relativo resolve contra o arquivo principal, não o que
inclui), a partir da `v1.15.0` o `generate()` já é de verdade
(espaçamento por palavra reservada — `print #1,1` ganha espaço só
depois do `print` — e limite de 256 caracteres por linha), e a
partir da `v1.16.0` os comentários exclusivos do Dignified
funcionam (`##` some em qualquer posição; um bloco de 3 cerquilhas
some inteiro; um bloco de duas aspas simples vira N linhas de
comentário classic reais), e a partir da `v1.17.0` um `:` clássico no
fim de linha também funde com a próxima (mantendo o próprio `:`,
diferente do `_`), e a partir da `v1.18.0` um cabeçalho REM
automático de 2 linhas é inserido e TAB é expandido pra espaço, e a
partir da `v1.19.0` um `_` fora do fim de linha vira o atalho de
`CALL` do MSX (`_CLS` equivale a `CALL CLS`, excluindo o nome
seguinte da renomeação de variável) — com isso todo o caminho textual
Dignified→Classic fechado —, e a partir da `v1.20.0` o resultado já
é tokenizado de verdade (`msx.CompileToBinary`, ligando ao tokenizer
MSX Batoken pronto desde a `v1.4.0`): o `CGK173.dmx` inteiro
compilado direto pra `.bmx` binário bate byte a byte contra o `.bmx`
real do `badig.py`. A partir da `v1.27.0` isso já tem um comando real
(`compilar`, ver "Uso" abaixo), e a partir da `v1.28.0` um segundo
comando (`execute`) fecha o ciclo completo, empacotando o resultado
num disco `.dsk` de teste e abrindo no openMSX de verdade.

O **ZX81** seguiu o mesmo caminho, só que mais rápido: a partir da
`v1.29.0` o tokenizer (`internal/platforms/zx81`) já converte texto
Classic ASCII numerado numa imagem `.p` completa (incluindo o ponto
flutuante oculto do ZX81), a partir da `v1.30.0` o `Description`/
`Lexer` já classificam texto ZX81 Dignified real em tokens, a partir
da `v1.31.0` o `Parser` já aloca variáveis de 1 letra (`counter=0` →
`z=0`, não 2 letras como o MSX), insere `LET` automaticamente (ZX81
clássico não tem atribuição nua) e expande `[?](linha,coluna)` →
`print at linha,coluna;`, e a `v1.32.0` validou tudo isso contra 2
programas ZX81 reais já existentes no projeto, byte a byte contra o
`badig.py` original. A partir da `v1.33.0` os comandos `compile`/
`execute` também funcionam pro ZX81, abrindo no EightyOne em vez do
openMSX. `remx` (diretiva Dignified pra reservar bytes crus numa
linha REM) e a renumeração automática de uma listagem numerada colada
direto continuam fora de escopo — ver `OUTLINE.md`, Bloco 3.

### Uso

```console
goBaDig programa.dmx
```

Sem nenhuma opção antes do nome do arquivo, converte: gera
`programa.amx` (listagem Classic numerada, mesma convenção de fim de
linha do `badig.py` original) e `programa.bmx` (binário tokenizado),
os dois no mesmo diretório de `programa.dmx`. No console (`--cli`),
o mesmo comando é `compile programa.dmx`. Os dois caminhos chamam a
mesma função (`msx.CompileFile`), que até a `v1.53.0` sempre usava os
defaults do `badig.py` original (numeração a partir de 10, passo 10,
cabeçalho REM de 2 linhas, TAB expandido em 4 colunas), ignorando
qualquer opção já configurada. Desde a `v1.54.0` (Bloco 5, Fase 1 do
`OUTLINE.md`), as opções persistidas pelos painéis de configuração —
seção 5 — já são lidas de verdade por este comando: `INITIAL_LINE`/
`LINE_INCREMENT`/`TAB_SIZE`/`REM_HEADER` (comuns, as 3 plataformas) e
`TRANSLATE_UNICODE`/`CONVERT_PRINT`/`STRIP_THEN_GOTO` (MSX -
`TRANSLATE_UNICODE` é comum no catálogo, mas só tem efeito no MSX por
enquanto). Desde a `v1.56.0` (Bloco 5, Fase 2), `STRIP_SPACES`/
`CAPITALIZE_ALL` (comuns, as 3 plataformas) também. Desde a `v1.57.0`
(Bloco 5, Fase 3a), `VARIABLE_REPORT`/`LINE_REPORT`/
`PRINT_REPORTS_TO_CONSOLE` também. Desde a `v1.58.0` (Bloco 5, Fase
3b), `LEXER_REPORT`/`PARSER_REPORT` também. Desde a `v1.59.0` (Bloco
5, Fase 3c), `LABEL_REPORT` também. Desde a `v1.60.0` (Bloco 5, Fase
4), `VERBOSE_LEVEL` também - **fecha o Bloco 5 por completo**. Só
`goBaDig <arquivo>` (não o console) também aceita sobrescrever
qualquer uma delas por uma única chamada, sem persistir (ver
"Sobrescrevendo opções por uma chamada" abaixo).

```console
goBaDig --execute programa.dmx
```

Compila, empacota o resultado num disco `.dsk` novo (o programa
compilado gravado como `AUTOEXEC.BAS` — convenção da própria ROM de
disco do MSX pra rodar um programa sozinho assim que o disco dá
boot, sem precisar digitar nada) e abre o openMSX (precisa estar no
`PATH`) com esse disco montado, pra testar o programa na hora. No
console, o mesmo comando é `execute programa.dmx`. Os dois chamam
`msx.BuildTestDisk` + `msx.RunInEmulator`, reaproveitando a
biblioteca `.DSK` (`internal/platforms/msx/dsk`, seção acima) e o
comando `compilar`. Os arquivos reais de sistema MSX-DOS
(`MSXDOS.SYS`/`COMMAND.COM`) não são incluídos no disco de propósito
(são software de terceiros sob copyright) — o disco mostra um breve
"Boot error" antes de cair pro `AUTOEXEC.BAS` sozinho; não é um bug,
é só apertar uma tecla. Nenhum protocolo de monitoramento de erro em
tempo real ainda (mapear erro de execução pra linha Dignified de
origem) — o emulador abre numa janela normal, pro usuário acompanhar
e interagir diretamente.

O mesmo ciclo funciona pro ZX81, trocando a extensão:

```console
goBaDig programa.dzx
```

Gera `programa.azx` (listagem Classic numerada) e `programa.p`
(imagem de memória completa, pronta pro emulador), no mesmo
diretório. No console, `compile programa.dzx`.

```console
goBaDig --execute programa.dzx
```

Compila e abre o EightyOne (precisa estar no `PATH`) direto com o
`.p` — sem nenhum passo de "empacotar num disco": o `.p` já é tudo
que o EightyOne precisa pra bootar no programa compilado, diferente
do MSX (que precisa de um disco com `AUTOEXEC.BAS`). No console,
`execute programa.dzx`.

E o mesmo ciclo pro ZX Spectrum, trocando a extensão de novo:

```console
goBaDig programa.dzs
```

Gera `programa.azs` (listagem Classic numerada) e `programa.tap`
(fita tokenizada), no mesmo diretório. No console, `compile
programa.dzs`.

```console
goBaDig --execute programa.dzs
```

Compila e abre o EightyOne direto com o `.tap` — diferente de
MSX/ZX81, o EightyOne do Spectrum recebe TAMBÉM um perfil de
configuração próprio (gerado automaticamente, cópia temporária, nunca
edita nenhum arquivo do usuário) como argumento, além da fita. No
console, `execute programa.dzs`. **Diferença deliberada do Python
original**: o `badig.py` real espera o EightyOne fechar antes de
voltar pro prompt pro Spectrum (mas não pro MSX/ZX81) — o `goBaDig`
não espera em nenhum dos três, por consistência entre as plataformas.

Os três caminhos (`.dmx`/`.dzx`/`.dzs`) escolhem o dialeto
automaticamente pela extensão do arquivo (`internal/cli/dialect.go`)
— nenhuma flag `-id` ainda, mas também não precisa de uma, já que a
extensão já diz tudo.

### Convertendo de volta: o DignifieR (ZX Spectrum, desde a `v1.65.0`; ZX81, desde a `v1.66.0`; MSX, desde a `v1.67.0`)

O caminho inverso do acima: um listado Classic numerado (`.AZS` pro
ZX Spectrum, `.AZX` pro ZX81, `.AMX` pro MSX — digitado à mão,
recebido de outra pessoa, ou extraído de uma máquina real) de volta
pro formato Dignified (`.DZS`/`.DZX`/`.DMX`). Mesmo comando
`compile`/`goBaDig`, só trocando a extensão de entrada:

```console
goBaDig programa.azs              # linha de comando direta (ZX Spectrum)
compile programa.azs              # console (--cli)
goBaDig programa.azx              # linha de comando direta (ZX81)
compile programa.azx              # console (--cli)
goBaDig programa.amx              # linha de comando direta (MSX)
compile programa.amx              # console (--cli)
```

No gerenciador de arquivos da TUI, `F2` sobre um `.AZS`/`.AZX`/`.AMX`
selecionado faz o mesmo (inclusive dentro do pré-processamento em
lote — ver seção 7). Gera `programa.dzs`/`programa.dzx`/`programa.dmx`
ao lado, sempre sobrescrevendo em silêncio. Remove os números de
linha reais, convertendo em labels (`{line_N}` no Spectrum, `{l_N}`
no ZX81 e no MSX) só os destinos de salto REAIS do programa
(`GOTO`/`GOSUB`/`RUN`/`RESTORE`/`LIST`/`LLIST`/`SAVE ... LINE` no
Spectrum; `GOTO`/`GOSUB`/`RUN`/`LIST`/`LLIST` no ZX81; `GOTO`/`GOSUB`/
`RUN`/`RESTORE`/`LIST`/`LLIST`/`RENUM`/`DELETE`/`AUTO`/`ERL`/`RESUME`/
`THEN`/`ELSE` no MSX) - o resto do texto é normalizado pra minúsculas,
e no ZX81 `PRINT AT r,c;` também é convertido pra `[?](r,c)`. No MSX,
`FOR`/`NEXT` com `:` entre eles (e só eles - `IF`/`THEN`/`ELSE` ficam
numa linha só por padrão) são desenrolados em linhas próprias
indentadas, igual ao estilo do `FOR`/`NEXT` escrito à mão no
Dignified.

Um salto que não seja um número de linha literal (uma variável ou
expressão) se comporta diferente em cada plataforma: no Spectrum é
aceito quando a numeração original tinha um passo constante, e
rejeitado com erro quando não tinha (o número original não sobrevive
pra apontar pro lugar certo depois da renumeração); no ZX81 e no MSX
nunca é erro — fica como estava. Pela mesma razão, um destino de
salto além do fim do programa é erro no Spectrum, mas no ZX81 e no
MSX só gera um label sem linha correspondente (fica "pendurado", mas
não trava a conversão). O ZX81 e o MSX resolvem isso de dois jeitos
diferentes, aliás: o ZX81 resolve um salto pra uma linha que não
existe pra PRÓXIMA linha real do programa (igual a ROM faz); o MSX
nunca resolve - o número que estava no código fonte vira o label,
exista a linha ou não (ex.: um `ON ERROR GOTO 0` de um programa real
que nunca tem linha 0 vira um `{l_0}` pendurado). Os dois também têm o
mesmo atalho: um `GOTO`/`GOSUB` (ou, no MSX, também um `IF...THEN`/
`ELSE`) que aponta pra sua PRÓPRIA linha vira `{@}` em vez de um label
de verdade.

Disponível pras 3 plataformas desde a `v1.67.0` - nenhuma das flags
de linha de comando dos 3 conversores originais está exposta em
nenhuma interface do goBaDig ainda, só os padrões de fábrica de cada
um.

### Escolhendo outro emulador

Cada plataforma tem um emulador padrão (openMSX, EightyOne), mas
`--execute` aceita um emulador alternativo, se ele já estiver no
`PATH`:

```console
goBaDig --execute --emulator fmsx programa.dmx
goBaDig --execute --emulator bluemsx+ programa.dmx
goBaDig --execute --emulator zesarux programa.dzx
goBaDig --execute --emulator zesarux programa.dzs
```

A flag `--emulator` pode vir antes ou depois do nome do arquivo. No
console, o emulador é um segundo argumento opcional:
`execute programa.dzs zesarux`.

Backends aceitos por plataforma:

| Plataforma | Padrão | Alternativas |
| --- | --- | --- |
| MSX | `openmsx` | `fmsx`, `bluemsx+` |
| ZX81 | `eightyone` | `zesarux` |
| ZX Spectrum | `eightyone` | `zesarux` |

ZEsarUX também emula MSX1, mas não entra como opção pro MSX — cobre
só MSX1, enquanto openMSX/fMSX/blueMSX+ cobrem MSX2/MSX2+ também.
Pedir um emulador que não existe pra aquela extensão (ex.
`--emulator zesarux programa.dmx`) é um erro claro, não cai
silenciosamente pro padrão. Nenhum dos backends usa nenhum protocolo
de controle remoto (como o ZRCP do ZEsarUX) ainda — é só abrir o
emulador com o arquivo certo, mesmo nível dos emuladores padrão.

Erro de conversão (arquivo não encontrado, sintaxe Dignified
inválida, etc.) imprime a mensagem na saída de erro e sai com código
diferente de zero (CLI) ou mostra a mensagem no próprio console
(`--cli`) — nenhum arquivo parcial é deixado pela metade nesse caso.

A TUI (gerenciador de arquivos, `F2`/`F9`) e a GUI (botões **Compilar**/
**Executar**, no gerenciador de arquivos e no editor) chamam a mesma
conversão que o CLI, nas três plataformas.

### Sobrescrevendo opções por uma chamada (desde a `v1.54.0`, `v1.56.0`, `v1.57.0`, `v1.58.0`, `v1.59.0`, `v1.60.0`)

Só `goBaDig <arquivo>` (a linha de comando direta, não o console) -
nunca altera o que está persistido, nem precisa abrir o console pra
testar um valor diferente uma vez:

```console
goBaDig --initial-line 100 --rem-header programa.dmx
goBaDig --no-rem-header --tab-size 2 programa.dmx
goBaDig --translate-unicode --convert-print print programa.dmx
```

| Flag | Opção equivalente | Efeito |
| --- | --- | --- |
| `--initial-line <n>` | `INITIAL_LINE` | primeira linha numerada |
| `--line-increment <n>` | `LINE_INCREMENT` | passo entre linhas |
| `--tab-size <n>` | `TAB_SIZE` | colunas por TAB ao carregar o arquivo |
| `--rem-header` / `--no-rem-header` | `REM_HEADER` | liga/desliga o cabeçalho REM de 2 linhas |
| `--translate-unicode` | `TRANSLATE_UNICODE` | traduz Unicode pro equivalente MSX (só MSX) |
| `--convert-print <?\|print>` | `CONVERT_PRINT` | converte `PRINT`↔`?` na saída (só MSX) |
| `--strip-then-goto <t\|g>` | `STRIP_THEN_GOTO` | remove um `THEN` ou `GOTO` adjacente redundante (só MSX) |
| `--strip-spaces` | `STRIP_SPACES` | remove todo espaço opcional da listagem gerada |
| `--capitalize-all` | `CAPITALIZE_ALL` | capitaliza toda palavra reservada na saída |
| `--variable-report` | `VARIABLE_REPORT` | grava/imprime o relatório de substituição de nome de variável |
| `--line-report` | `LINE_REPORT` | grava/imprime o relatório de correspondência entre linha Dignified e linha Classic |
| `--print-reports-to-console` | `PRINT_REPORTS_TO_CONSOLE` | imprime os relatórios no console em vez de gravar em arquivo |
| `--lexer-report` | `LEXER_REPORT` | grava/imprime a saída bruta do lexer |
| `--parser-report` | `PARSER_REPORT` | grava/imprime a saída bruta do parser |
| `--label-report` | `LABEL_REPORT` | anota cada linha gerada com o label/função que ela declara ou referencia |
| `--verbose-level <n>` | `VERBOSE_LEVEL` | nível de detalhe das mensagens de conversão, 0 (silencioso) a 5 (detalhado) |

Cada flag presente sobrescreve só aquele valor, só pra esta chamada -
rodar `settings` depois confirma que o persistido continua o mesmo.
Um valor inválido (`--initial-line abc`, `--convert-print nada`) é um
erro claro, sem compilar nada.

Exemplos de referência (fonte Dignified real, do projeto Python
original, úteis para entender a sintaxe enquanto o conversor Go não
existe) estão em `badig/examples/`. Os exemplos oficiais do projeto Go
ficarão em [`examples/`](../examples/README.md), um por plataforma.

### Compilando Assembly com ASMSX (desde a `v1.50.0`)

Um projeto MSX BASIC pode ter arquivos `.asm` (Z80 Assembly) ao lado
do BASIC - goBaDig não reimplementa o compilador, só integra o
**asMSX** (projeto externo, GPLv3) como ferramenta: `compile
<arquivo.asm>` funciona exatamente como `compile <arquivo.dmx>`, só
que delega pro asMSX em vez do motor próprio:

```console
goBaDig programa.asm              # linha de comando direta
compile programa.asm              # console (--cli)
```

No gerenciador de arquivos da TUI, `F2` sobre um `.asm` selecionado
faz o mesmo. O caminho do executável é resolvido em cascata: primeiro
a opção `ASMSX_PATH` (painel `Setup > MSX`, ou `set ASMSX_PATH
<caminho>` no console), se configurada e o arquivo existir; senão o
`PATH` do sistema (`asmsx`). Sem nenhum dos dois, o erro é claro
("asmsx not found in PATH"). Sucesso reporta o caminho do `.bin`
gerado (convenção padrão do asMSX sem diretiva de saída alternativa
no `.asm` - `.rom`/`.cas`/`.wav`/`.com` dependem de uma diretiva
dentro do próprio arquivo e não são detectados automaticamente nesta
versão).

O manual completo do asMSX (sintaxe, diretivas, parâmetros de linha
de comando) está embutido no mesmo sistema de referência da seção 9:
`--man asmsx`/console `man asmsx`, ou o menu **Manual** do WibEdit.

### Chamando a rotina Assembly do BASIC: `[INCBLOAD]` (desde a `v1.51.0`)

Depois de compilar o `.asm` (seção anterior), a macro Dignified
`[INCBLOAD]("arquivo.asm")`, escrita no `.dmx`, liga o `.bin` gerado
de volta ao programa BASIC - o primeiro dos três formatos de ponte
Assembly→BASIC que o MSXIDE do próprio autor já oferece ("BLOAD
direto"; os outros dois, `[INCDATA]` e `incfile`, chegaram na
`v1.53.0` - ver abaixo). Em cada compilação do `.dmx`, a macro expande
para:

```basic
BLOAD"ARQUIVO.BIN":DEFUSR=&Hxxxx
```

onde `&Hxxxx` é o endereço de entrada da rotina, descoberto
automaticamente a partir da diretiva `.START` do `.asm` (ou `.ORG`, se
não houver `.START`) - inclusive quando `.START`/`.ORG` apontam para
um rótulo em vez de um número literal, resolvido pelo arquivo `.sym`
que o próprio asmsx gera junto com o `.bin`. Depois do `BLOAD`, o
programa chama a rotina normalmente onde for preciso:

```basic
x = usr(0)
print usr(0)
```

Exige que `arquivo.asm` já tenha sido compilado (seu `.bin` precisa
existir) - a macro nunca compila o Assembly por conta própria, e nada
é escrito no `.dmx`: a expansão acontece só em memória, a cada
compilação, então mudar o endereço no `.asm` e recompilar os dois
(`.asm` primeiro, depois o `.dmx`) já atualiza tudo automaticamente.
Detalhes completos, incluindo uma limitação conhecida sobre nomes de
rótulo, em `--man incbload`/console `man incbload`.

### Embutindo a rotina no `.dmx`: `[INCDATA]` (desde a `v1.53.0`)

O segundo formato de ponte: `[INCDATA]("arquivo.asm")`, escrita no
`.dmx`, embute os próprios bytes da rotina compilada direto no
programa, via `DATA`/`READ`/`POKE` - diferente do `[INCBLOAD]`, o
programa gerado não precisa de nenhum `.bin` externo em tempo de
execução (útil pra distribuição em fita/CAS, ou qualquer caso em que
levar um segundo arquivo não é prático). Exige que `arquivo.asm` tenha
sido compilado com a diretiva `.BASIC` (lê só o cabeçalho MSX-BASIC do
`.bin` - endereços de início/execução - e os bytes que vêm depois
dele, nunca o `.asm` nem um `.sym`). Em cada compilação do `.dmx`, a
macro expande para o equivalente a:

```basic
restore {@}:for i=0 to N-1:read b$:poke endereço+i,val("&h"+b$):next i:defusr=&Hxxxx
data XX,XX,XX,...
```

(`{@}` aponta pra própria linha, garantindo que o ponteiro de `DATA`
sempre comece nestas linhas, mesmo que o resto do programa use `DATA`
em outro lugar.) Depois disso, a chamada é igual à do `[INCBLOAD]`
(`x=usr(0)`/`print usr(0)`). Nada é escrito no `.dmx` - a expansão
acontece só em memória, a cada compilação. Detalhes completos em
`--man incdata`/console `man incdata`.

### Reaproveitando bytes em outro `.asm`: `incfile` (desde a `v1.53.0`)

O terceiro e último formato de ponte - o único que não tem nada a ver
com BASIC: o comando `incfile <arquivo.asm>` (console, ou `goBaDig
--incfile <arquivo.asm>` direto na linha de comando) gera um
`<arquivo>.inc` com os bytes do `.bin` já compilado, no formato `defb`
do asMSX, pronto pra **outro** `.asm` incluir com sua própria diretiva
`.INCLUDE "arquivo.inc"` - reaproveita o código de máquina de uma
rotina já compilada sem recompilar a fonte. Se o `.bin` tiver o
cabeçalho do MSX-BASIC (`.BASIC` foi usado), ele é removido
automaticamente; um `.bin` sem esse cabeçalho (rotina compilada sem
`.BASIC`, já que nunca precisou ser carregada direto por um `BLOAD`)
é usado como está. Exige que `arquivo.asm` já tenha sido compilado.
Detalhes completos em `--man incfile`/console `man incfile`.

### Remtags: configurando a conversão dentro do `.dmx`/`.dzx`/`.dzs` (desde a `v1.74.0`)

Uma **remtag** é uma linha inteira `##BB:nome=valor` (nome sem
distinção de maiúsculas) que configura a conversão a partir do próprio
código-fonte - a camada de **maior prioridade**: vence as opções
persistidas e as flags da linha de comando. Pro lexer é só um
comentário `##`. Um valor vazio (`##BB:export_file=`) mantém o valor
atual; um valor inválido (`##BB:em_run=talvez`) aborta a conversão com
o erro correspondente. `##BB:HELP=true` lista todas as remtags do
dialeto (copie e cole) e para sem converter. Uma remtag desconhecida
gera o aviso `Remtag not available: NOME` (nível de verbose 2 ou mais,
o padrão é 3).

| Remtag | Dialetos | O que faz |
|---|---|---|
| `EXPORT_FILE` | todos | Nome/caminho da listagem ASCII gerada (e, a partir dele, do binário e dos relatórios). Caminho relativo vale a partir do arquivo-fonte; `pasta/` mantém o nome do fonte; sem extensão, usa a do dialeto |
| `ARGUMENTS` | todos | As mesmas flags de conversão da linha de comando (`--initial-line 100 --strip-spaces ...`, ver "Sobrescrevendo opções"), aplicadas por cima das opções e flags |
| `HELP` | todos | `true` mostra as remtags e para |
| `TK_TOKENIZE` | todos | `false` para na listagem ASCII, sem gerar `.bmx`/`.p`/`.tap` (o padrão é gerar) |
| `TK_DEL_ASCII` | todos | `true` apaga a listagem ASCII depois de gerar o binário |
| `BAS2ROM`, `BAS2ROM_ARGS` | MSX | ver a seção do MSXBAS2ROM abaixo |
| `EM_RUN` | todos | `true` abre o emulador depois de converter (openMSX no MSX, EightyOne no ZX81/Spectrum) |
| `EM_MACHINE`, `EM_EXTENSION` (`nome` ou `nome:extX`), `EM_SETTING`, `EM_NOTHROTTLE` | MSX | Opções do openMSX; valem também no `execute` (openMSX e ROMs do MSXBAS2ROM) |
| `EM_PATH`, `EM_SETTING` | Spectrum | Executável do EightyOne e INI a copiar pra sessão (também no `execute`) |
| `SP_MODEL` | Spectrum | `48` (padrão) ou `128` |
| `TK_NAME`, `TK_FORMAT` (`tap`, `tzx`, `both`, `z80`, `sna`, `all`), `TK_AUTORUN` (`-1` ou `0-9999`) | Spectrum | Nome no cabeçalho da fita, formato e linha de autorun. Um `EM_RUN` sem `TK_AUTORUN` autorun na linha 0, como no original. `z80`/`sna` são snapshots nativos (desde a `v2.0.0`, ver abaixo) - `SP_MODEL=128` os recusa, só valem no 48K |
| `TK_LIST` (`0-32`, `0` desliga) | MSX | Desde a `v2.0.0`: gera `.lmx` junto do `.bmx`, um dump byte a byte do tokenizado ao lado de cada linha-fonte (uso de depuração, não afeta a conversão) - `0` (ou ausente) não gera o arquivo |

**Reconhecidas, mas ainda não suportadas** (usá-las gera o aviso
`Remtag not supported yet`): `TK_VERBOSE`, `EM_MONITOR`, `EM_VERBOSE`
(use `VERBOSE_LEVEL`). As remtags do CoCo não existem porque o CoCo
ainda não foi portado. `execute` respeita `EXPORT_FILE`, `TK_*`,
`SP_MODEL` e `EM_*`; as flags de `ARGUMENTS` só valem em `compile`/
`goBaDig arquivo` (o `execute` já ignorava as opções persistidas).

### Snapshots Z80/SNA nativos (desde a `v2.0.0`)

`TK_FORMAT=z80` ou `TK_FORMAT=sna` (ZX Spectrum, só 48K) geram o
snapshot de memória diretamente em Go, sem Python nem SkoolKit: como o
goBaDig só gera fitas com BASIC tokenizado puro (nunca código de
máquina nem variáveis pré-existentes), o estado da memória depois de
"LOAD e parar" é determinístico a partir dos bytes do programa - não
precisa de emulação Z80 nenhuma. Os bytes cosméticos que a ROM real
deixaria variáveis entre execuções (a tela de carregamento, os
registradores `HL`/`R`, um pequeno trecho de rascunho logo após a
`E_LINE` e a pilha já descartada abaixo do `SP`) usam valores fixos em
vez de reproduzir exatamente uma simulação real - nenhum deles é lido
de volta pelo BASIC depois do LOAD.

### Compilando para ROM com o MSXBAS2ROM (desde a `v1.74.0`)

O [MSXBAS2ROM](https://github.com/amaurycarvalho/msxbas2rom) é um
compilador externo que transforma uma listagem MSX-BASIC ASCII numa
**ROM**. Sua linguagem tem palavras-chave que o MSX-BASIC original não
tem (`PLYPLAY`, `TILE`, `WRTVRAM`, `RESOURCE`, ...) e algumas com
pequenas diferenças. Pra usá-lo num `.dmx`, ligue o modo com a remtag
(uma linha `##BB:nome=valor`, um comentário `##` pro lexer, lido numa
passagem separada - a camada de configuração de maior prioridade):

```
##BB:BAS2ROM=true
##BB:BAS2ROM_ARGS=-x --scc
```

Com `BAS2ROM=true`:

- o lexer passa a reconhecer as palavras-chave do MSXBAS2ROM (a lista
  vem do próprio `lexeme.cpp` do projeto, menos o que o MSX-BASIC já
  tem; `INCLUDE` continua sendo o `INCLUDE` do Dignified) - elas são
  tratadas como palavras reservadas (espaçamento, `DECLARE`, chamadas
  de função), nunca como variável;
- o editor (TUI e GUI) destaca e autocompleta essas palavras, ao vivo,
  assim que a remtag aparece no arquivo; `Shift+F1` (TUI) sobre uma
  delas abre a **referência do próprio MSXBAS2ROM** - sintaxe,
  parâmetros, aliases, notas e se a forma é suportada - e, se a
  palavra não existir lá, o dicionário MSX BASIC. O índice completo da
  linguagem (instruções, funções, subcomandos `CMD`, tipos de dados,
  limitações, formatos de ROM) está em `man bas2rom`, e uma palavra em
  `man bas2rom:NOME` (ex.: `man bas2rom:wrtvram`);
- **nada é tokenizado**: o `compile` grava só a listagem `.amx`
  (ASCII, e remove um `.bmx` antigo) e roda o `msxbas2rom` nela. O
  "binário" que o `compile`/`goBaDig arquivo.dmx` informa passa a ser a
  `.rom` (`arquivo.rom`, ou `arquivo[ASCII8].rom` etc. conforme o tipo).
  Se o `msxbas2rom` falhar, a saída dele (com as linhas
  `arquivo.amx:N: ERROR: ...`) vira a mensagem de erro e o `.amx`
  continua no disco pra conferir o número da linha;
- `BAS2ROM_ARGS` (opcional) passa argumentos extras ao `msxbas2rom`
  (tipo da ROM: `-x`/`--ascii8`, `--scc`, `--konami`, `--ascii16`,
  `-a`...; rode `msxbas2rom` sem argumentos pra ver todos);
- `execute` (`--execute`) abre a ROM como cartucho no **openMSX** e no
  **blueMSX+** (o fMSX não é suportado pra ROMs).

**Onde fica o `msxbas2rom`** - procurado nesta ordem: a opção
`BAS2ROM_PATH` (painel `Setup > MSX`, ou `set BAS2ROM_PATH <caminho>`),
`bin/msxbas2rom(.exe)` ao lado do goBaDig e o `PATH`. Pra baixá-lo da
release oficial mais recente (GitHub) e instalar em `bin/`: botão
**Get MSXBAS2ROM** (TUI) / **Download MSXBAS2ROM** (GUI) no painel
`Setup > MSX`, o comando `installbas2rom` do console ou `goBaDig
--install-bas2rom`. (No painel, aperte **Apply** depois pra gravar o
caminho em `BAS2ROM_PATH`; isso é opcional, já que `bin/` é procurado
sozinho.)

## 7. Rodar em um emulador

**(pendente)**

Ver [`RESOURCES.md`](RESOURCES.md) para onde obter cada emulador e
`OUTLINE.md` (Blocos 2-4) para o estado da integração por plataforma.

## 8. Testes

**(pendente)**

O projeto Python original tem suítes de teste para ZX81
(`badig/zx81/test_tokenizer_zx81.py`) e ZX Spectrum
(`badig/zxspectrum/test_zxspectrum.py`) com vetores de bytes conhecidos —
esses testes servem de **golden-master** para validar a reescrita em Go
byte a byte. O módulo MSX não tinha suíte de testes no original; os
vetores próprios já foram gerados rodando o tokenizer Python real
(`badig/msx/test_tokenizer_msx.py`, 13 casos — não versionado, já que
`badig/` inteiro é histórico local) e copiados, versionados, em
[`docs/golden-vectors/msx-tokenizer.md`](golden-vectors/msx-tokenizer.md)
(ver `OUTLINE.md`, Bloco 0). O tokenizer MSX em Go
(`internal/platforms/msx`) já passa todos os 13 byte-exato (ver
`go test ./internal/platforms/msx/...` e `OUTLINE.md`, Bloco 2).

O primeiro pacote do próprio motor em Go (`internal/core`: tipos
`Token`/`Position`, o contrato `Description`/`Lexer`/`Parser`/
`Settings`, e o pipeline `Lex`→`Parse`→`Generate`) já tem testes
automatizados validando o contrato contra uma plataforma fictícia
mínima — ver `go test ./internal/core/...` e `OUTLINE.md`, Bloco 1.

## 9. Integração com editores

Suporte planejado, por ordem de prioridade (ver `OUTLINE.md`, Bloco 8):

1. **Visual Studio Code** — **desde a `v1.78.0`**, um único VSIX cobrindo
   os três dialetos (MSX, ZX81, ZX Spectrum), substituindo as três
   extensões separadas do projeto Python. Fonte em `editors/vscode/`
   (não publicada na loja oficial ainda): 6 linguagens namespaced
   (`badig-{msx,zx81,spectrum}-{dignified,classic}`), realce de sintaxe
   (gramáticas TextMate herdadas das 3 extensões antigas, conteúdo
   inalterado), snippets, os 7 temas do MSX e uma única configuração
   `badig.exePath` (aponta pro executável do goBaDig, sem mais
   Python/interpretador). Um `.vscode/tasks.json` de modelo (em
   `editors/vscode/.vscode/`, copiar pro próprio projeto) traz 3 tarefas
   — converter / converter e executar / converter e executar com
   emulador à escolha — que servem os 6 modos de linguagem de uma vez,
   já que o `goBaDig` decide sozinho plataforma e direção pela extensão
   do arquivo; o erro de compilação do CLI direto agora também traz uma
   linha `arquivo:linha:coluna: error: mensagem`, reconhecida pelo
   `problemMatcher` da extensão. Testes de gramática automatizados
   (`npm test`, em `editors/vscode/test/test-grammar.js`) cobrem 5 dos 6
   modos de linguagem (MSX classic só tem teste de fumaça — gramática
   herdada em formato de dump hex, não mapeada a fundo ainda).
2. **Sublime Text** — pacotes equivalentes (syntax, build system,
   snippets), um por plataforma ou unificados, a definir. Ainda não
   começado.
3. **Editor próprio** (baseado no Norton Editor 2.0) — **integrado a
   partir da `v1.2.0`**: o editor **WibEdit**, portado do projeto
   `wibworks` do mesmo autor, está embutido na TUI (`Editor > Open`,
   ver seção 5). Desde a `v1.73.0`, a GUI também tem sua própria versão
   do WibEdit, com paridade de função/tecla com a da TUI (Fases 1 e 2
   de um plano de 5 - ver seção 5 abaixo). `msxide`/`paleobasic`
   (outras implementações do NE do usuário) continuam só como
   referência, não foram as escolhidas para esta integração. Ver
   `docs/RESOURCES.md`.
4. **Notepad++ e UltraEdit** — avaliação de viabilidade (provavelmente
   via arquivos de realce de sintaxe/UDL próprios de cada editor),
   prioridade baixa, "se for possível".

### Sistema de ajuda e manuais de BASIC embutidos

- **CLI**: `--help` (opções) e `--man [tópico]` (referência estilo
  `man` do Unix — desde a `v1.48.0`, um índice real de tópicos
  (`internal/man`), cobrindo os próprios comandos do BaDig e, desde a
  `v1.49.0`, o **dicionário completo de BASIC do MSX** (`--man abs`,
  `--man print`, `--man msx` para o índice do dicionário) - 181
  verbetes transcritos do livro "Linguagem BASIC MSX" (Denise Santoro
  Cruz, 1986) e do manual MSX2+/FM da ACVS, reaproveitando material já
  existente do usuário em `msxide`/`paleobasic`. Desde a `v1.50.0`,
  `--man asmsx` traz também o manual completo do compilador **asMSX**
  (sintaxe, diretivas, parâmetros de linha de comando), e desde a
  `v1.51.0`, `--man incbload` documenta a macro `[INCBLOAD]` que liga
  o `.bin` do asMSX de volta ao BASIC - ver "6.
  Converter um programa Dignified" acima. Desde a `v1.52.0`, `--man
  asmbios`/console `man asmbios` lista todos os endereços predefinidos
  do asMSX (rotinas da BIOS e variáveis de sistema, diretivas
  `.BIOS`/`.BIOSVARS`), e `--man <nome>` resolve diretamente um desses
  nomes (ex. `--man chput`, `--man himem`) quando não é também um
  comando de BASIC já conhecido (nesse caso o comando de BASIC vence).
  Desde a `v1.53.0`, `--man incdata`/console `man incdata` documenta
  a macro `[INCDATA]` (DATA/READ/POKE embutido) e `--man incfile`/
  console `man incfile` documenta o comando `incfile` (`.inc`
  reusável) - os dois formatos de ponte que faltavam depois do
  `[INCBLOAD]` - ver "6. Converter um programa Dignified" acima — ver
  `docs/RESOURCES.md` e `OUTLINE.md`, seção 10.7.
- **Console** (`--cli`): `man [tópico]` é o mesmo índice/referência do
  `--man`, com autocompletar Tab dos tópicos disponíveis.
- **TUI**: além da ajuda tradicional via menu `Help > About`, o
  WibEdit tem desde a `v1.48.0` o menu **`Manual`** (tecla `M`), um
  visualizador em tela cheia da mesma referência (ver seção 5). Desde
  a `v1.49.0`, `Shift+F1` abre a página do dicionário MSX para a
  palavra sob o cursor diretamente nesse visualizador; em ZX81/ZX
  Spectrum (sem dicionário equivalente), cai no índice geral.
- **GUI**: ainda não chama nenhum desses comandos.

**(pendente)** — o pacote VS Code (`editors/vscode/`) já existe e foi
testado, mas ainda não foi publicado na loja oficial; o Sublime Text
continua sem pacote próprio. Os pacotes Python antigos
(`badig/*/VSCode Extension/`, `badig/*/Sublime Package/`) continuam
como referência local, gitignored.

## 10. Solução de problemas

### A tela da TUI aparece com caracteres sobrando/"grudados"

Em alguns terminais (relatado no Windows Terminal), a tela da TUI
(incluindo o gerenciador de arquivos) pode ocasionalmente mostrar
caracteres sobrando coladas no fim de alguns atalhos da barra de
status, como se duas palavras tivessem ficado "grudadas". Isso não é
um problema no texto em si (a lógica por trás da barra de status está
correta) — é a tela do terminal ficando dessincronizada em relação ao
tamanho real da janela, algo que redimensionar a janela manualmente já
corrige.

Pressione **Ctrl+L** a qualquer momento (funciona na tela principal, no
gerenciador de arquivos, no editor e no agente) para forçar um redesenho
completo da tela sem precisar redimensionar a janela — é a mesma
convenção usada por `bash`, `vim`, `tmux` e outros programas de
terminal para "atualizar a tela".

Problemas conhecidos do projeto Python original que o Go deve evitar por
desenho (não é algo que o usuário final deste manual precise contornar):
exit code sempre 0 em erro silencioso, launcher EightyOne travando ao
abrir Spectrum 128K automaticamente, monitoramento de erro do openMSX
não funcionando no Windows. Ver `OUTLINE.md` para detalhes e decisões.
