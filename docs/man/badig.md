# compile

## SINOPSE

```
goBaDig <arquivo.dmx|arquivo.dzx|arquivo.dzs>
compile <arquivo.dmx|arquivo.dzx|arquivo.dzs>   (modo console)
```

## DESCRIÇÃO

Converte um arquivo Dignified (MSX ".dmx", ZX81 ".dzx" ou ZX Spectrum
".dzs") na listagem Classic numerada e no binário tokenizado do
dialeto correspondente, no mesmo diretório do arquivo de entrada:
".amx"/".bmx" para MSX, ".azx"/".p" para ZX81, ".azs"/".tap" para ZX
Spectrum. O dialeto é escolhido pela extensão do arquivo, não por uma
opção separada.

Desde a "v1.54.0", as opções já configuradas via "set"/painel de
configuração (INITIAL_LINE/LINE_INCREMENT/TAB_SIZE/REM_HEADER/
TRANSLATE_UNICODE comuns, mais CONVERT_PRINT/STRIP_THEN_GOTO do MSX -
ver "man set") são lidas de verdade na hora de compilar, em toda
interface (CLI/console/TUI/GUI) - antes disso, essas opções podiam ser
configuradas mas não tinham efeito nenhum na conversão. Desde a
"v1.56.0", STRIP_SPACES/CAPITALIZE_ALL (comuns às 3 plataformas) também
chegam de verdade na compilação. Desde a "v1.57.0", VARIABLE_REPORT/
LINE_REPORT e o toggle PRINT_REPORTS_TO_CONSOLE também - gravam
"<base>_variables.txt"/"<base>_lines.txt" junto do arquivo convertido
(ou imprimem no console, com PRINT_REPORTS_TO_CONSOLE) - ver "man
set". Desde a "v1.58.0", LEXER_REPORT/PARSER_REPORT também - gravam
"<base>_lexer.txt"/"<base>_parser.txt" (dump bruto de cada token,
pra depuração; também respeitam PRINT_REPORTS_TO_CONSOLE). Desde a
"v1.59.0", LABEL_REPORT também - fecha os "5 relatórios" do BADIG
original: anota cada linha gerada com o label/função que ela declara
(`<nome`) ou referencia (`>nome` pra jump/chamada, `*nome` pra saída
de loop) - diferente dos outros, NÃO é um arquivo separado, é um
comentário à direita na própria linha gerada (separador por
plataforma: `'` no MSX, `REM` no ZX81, `: REM ` no ZX Spectrum).
Desde a "v1.60.0", VERBOSE_LEVEL também - **fecha o Bloco 5 por
completo**: controla o nível de detalhe das mensagens de conversão
(0 silencioso a 5 detalhado, default 3), tanto a cascata de progresso
("Basic Dignified: ...", "Converting: ...", "Lexing.", "N tokens
created in Xs.", etc - níveis 3 a 5) quanto os 5 avisos não-fatais do
`DECLARE` (nível 2, nunca impressos antes desta versão - ver "man
declare"). Com o default de fábrica (3), toda compilação passa a
mostrar 2 linhas de progresso que antes não apareciam. Só "goBaDig
<arquivo>" (linha de comando direta, não o console) também aceita
sobrescrever qualquer uma delas por uma única chamada, sem persistir:
"--initial-line"/"--line-increment"/"--tab-size"/"--rem-header"/
"--no-rem-header"/"--translate-unicode"/"--convert-print"/
"--strip-then-goto"/"--strip-spaces"/"--capitalize-all"/
"--variable-report"/"--line-report"/"--print-reports-to-console"/
"--lexer-report"/"--parser-report"/"--label-report"/
"--verbose-level" (ver "goBaDig --help").

# execute

## SINOPSE

```
goBaDig --execute [--emulator <nome>] <arquivo.dmx|arquivo.dzx|arquivo.dzs>
execute <arquivo.dmx|arquivo.dzx|arquivo.dzs> [emulador]   (modo console)
```

## DESCRIÇÃO

Compila o arquivo (como "compile") e abre o resultado num emulador
real, pronto pra testar: MSX gera um disco ".dsk" de teste (o programa
compilado como AUTOEXEC.BAS) e abre no openMSX; ZX81 gera o ".p" direto
e abre no EightyOne; ZX Spectrum gera o ".tap" direto e abre também no
EightyOne. O emulador precisa estar disponível no PATH do sistema.

"--emulator"/o segundo argumento de "execute" escolhe outro emulador
em vez do padrão de cada plataforma: MSX aceita "openmsx" (padrão),
"fmsx" ou "bluemsx+"; ZX81 e ZX Spectrum aceitam "eightyone" (padrão)
ou "zesarux".

# set

## SINOPSE

```
set <OPCAO> [VALOR]
```

## DESCRIÇÃO

Sem VALOR, mostra o valor atual da opção. Com VALOR, valida e grava o
novo valor. A opção é procurada primeiro nas opções comuns (Basic
Dignified), depois nas opções do dialeto atual - troque o dialeto
atual com "dialect <nome>" se a opção pertencer a outro dialeto.

Desde a "v1.54.0", estas opções já têm efeito real em "compile"/
"goBaDig <arquivo>" (ver "man compile"): INITIAL_LINE/LINE_INCREMENT/
TAB_SIZE/REM_HEADER (comuns, as 3 plataformas), TRANSLATE_UNICODE/
CONVERT_PRINT/STRIP_THEN_GOTO (TRANSLATE_UNICODE é comum no catálogo,
mas só tem efeito no MSX por enquanto; CONVERT_PRINT/STRIP_THEN_GOTO
são exclusivas do MSX). Toda outra opção (STRIP_SPACES/
CAPITALIZE_ALL/VERBOSE_LEVEL/os relatórios, e quase tudo fora de
"core"/"msx") ainda é só configuração sem efeito na conversão -
próximos passos documentados no `OUTLINE.md`, Bloco 5.

# projectset

## SINOPSE

```
projectset <projeto> <OPCAO> [VALOR]
```

## DESCRIÇÃO

A versão por projeto de "set" (ver "man set"): sem VALOR, mostra o
valor EFETIVO da opção para aquele projeto - a própria opção
("override do projeto") se houver uma, senão o valor global herdado
("herdado do global"). Com VALOR, grava um override que vale só para
aquele projeto, sem alterar o valor global nem o de nenhum outro
projeto.

Um projeto compilado automaticamente usa o override de qualquer
arquivo que esteja dentro da sua própria pasta (a mesma pasta
registrada ao criar o projeto, "Ctrl+N" no gerenciador de arquivos da
TUI) - não é preciso escolher o projeto manualmente na hora de
compilar, em nenhuma das três interfaces (CLI/console/TUI).

Desde a "v1.60.0" (OUTLINE.md, Bloco 6, "override de opção por
projeto"), fecha o único gap real que faltava na paridade TUI/CLI/
console - antes disso só existia configuração global.

# projectclear

## SINOPSE

```
projectclear <projeto> <OPCAO>
```

## DESCRIÇÃO

Remove o override de "projeto" para "OPCAO", se houver um - a partir
daí a opção volta a herdar o valor global pra aquele projeto. Não é
erro chamar isso numa opção que já não tinha override.

# projectsettings

## SINOPSE

```
projectsettings <projeto>
```

## DESCRIÇÃO

Lista só os overrides que "projeto" tem de verdade (não os valores
herdados do global) nas opções comuns (Basic Dignified) e no dialeto
atual da sessão de console.

# settings

## SINOPSE

```
settings
```

## DESCRIÇÃO

Lista todas as opções (e seus valores atuais) das opções comuns (Basic
Dignified) e do dialeto atual.

# dialect

## SINOPSE

```
dialect [nome]
```

## DESCRIÇÃO

Sem argumento, mostra o dialeto atual da sessão de console e a lista
dos disponíveis. Com um nome (msx, zx81 ou zxspectrum), troca o
dialeto atual - usado por "set"/"settings" para saber em qual conjunto
de opções procurar uma chave que não seja comum aos três.

# theme

## SINOPSE

```
theme [nome]
```

## DESCRIÇÃO

Sem argumento, mostra o tema ativo do console e a lista dos
disponíveis. Com um nome, troca o tema ativo.

# version

## SINOPSE

```
version
```

## DESCRIÇÃO

Mostra a versão do goBaDig (bloco, feature e build, no esquema X.Y.Z
próprio do projeto - ver CHANGELOG.md, não é SemVer).

# man

## SINOPSE

```
goBaDig --man [tópico]
man [tópico]   (modo console)
```

## DESCRIÇÃO

Sem tópico, mostra o índice de tópicos disponíveis. Com um tópico,
mostra a página de referência correspondente - os próprios comandos do
goBaDig (como este documento), o dicionário de BASIC do MSX e o manual
do compilador Assembly ASMSX.

# incbload

## SINOPSE

```
[INCBLOAD]("arquivo.asm")
```

## DESCRIÇÃO

Ponte entre um programa Assembly (compilado com o asMSX, ver
"man asmsx") e o programa MSX BASIC que o chama. Só existe em projetos
MSX (".dmx") e exige que "arquivo.asm" já tenha sido compilado antes
(comando "compile"/tecla F2) - ela nunca compila o Assembly por conta
própria, só lê o que já foi gerado.

Em cada compilação do ".dmx", "[INCBLOAD]("arquivo.asm")" é expandido
para o equivalente a:

```
BLOAD"ARQUIVO.BIN":DEFUSR=&Hxxxx
```

onde "ARQUIVO.BIN" é o binário que o asMSX gerou e "&Hxxxx" é o
endereço de entrada da rotina, lido automaticamente da diretiva
".START" do ".asm" (ou de ".ORG", se não houver ".START") - incluindo
o caso em que ".START"/".ORG" apontam pra um rótulo em vez de um
número, resolvido pelo arquivo ".sym" que o próprio asMSX gera junto
com o ".bin". Sem o sufixo ",R" do BLOAD, de propósito: ele dispara a
execução automaticamente ao carregar, o que serve pra um programa que
toma conta da máquina inteira, não pra uma rotina pensada para ser
chamada (inclusive repetidas vezes) via USR() - depois do BLOAD, o
programa BASIC chama a rotina normalmente com "x=USR(0)" ou
"print USR(0)", onde for preciso.

Como nada é escrito no ".dmx" - a expansão acontece só em memória, a
cada compilação - mudar o ".ORG"/".START" do ".asm" e recompilar os
dois (".asm" primeiro, depois o ".dmx") já basta pra atualizar o
endereço automaticamente, sem editar nada à mão.

Limitação conhecida: um rótulo cujo nome parece um número hexadecimal
válido com sufixo "h" (ex. um rótulo chamado "ABh") pode ser lido como
literal numérico em vez de rótulo - evite nomes assim numa linha
".START"/".ORG" usada com INCBLOAD.

# incdata

## SINOPSE

```
[INCDATA]("arquivo.asm")
```

## DESCRIÇÃO

A segunda das 3 pontes Assembly->BASIC do asMSX (a primeira é
"[INCBLOAD]", ver "man incbload"): em vez de um "BLOAD" de um arquivo
".bin" separado, embute os próprios bytes da rotina compilada direto
no ".dmx", via "DATA"/"READ"/"POKE" - o programa gerado não precisa de
nenhum arquivo externo em tempo de execução (útil pra distribuição em
fita/CAS, ou qualquer caso em que levar um segundo arquivo não é
prático).

Só existe em projetos MSX (".dmx") e exige que "arquivo.asm" já tenha
sido compilado antes (comando "compile"/tecla F2) com a diretiva
".BASIC" - ela nunca compila o Assembly por conta própria, só lê o
cabeçalho MSX-BASIC (endereços de início/execução) e os bytes do
".bin" que o asMSX já gerou.

Em cada compilação do ".dmx", "[INCDATA]("arquivo.asm")" é expandido
para o equivalente a um laço que lê os bytes de linhas "DATA" e os
grava na memória com "POKE", terminando com o "DEFUSR" da rotina:

```
RESTORE {@}:FOR i=0 TO N-1:READ b$:POKE endereço+i,VAL("&H"+b$):NEXT i:DEFUSR=&Hxxxx
DATA XX,XX,XX,...
```

Depois disso, o programa BASIC chama a rotina normalmente com
"x=USR(0)" ou "print USR(0)", onde for preciso. O "RESTORE {@}"
aponta pra própria linha, garantindo que o ponteiro de DATA sempre
comece nas linhas desta expansão, mesmo que o resto do programa use
"DATA" em outro lugar - nada é inserido como rótulo/GOSUB/RETURN
separado, tudo acontece em linha, no exato ponto onde a macro foi
escrita.

Como nada é escrito no ".dmx" - a expansão acontece só em memória, a
cada compilação - recompilar o ".asm" com bytes diferentes e depois o
".dmx" já atualiza tudo automaticamente.

# incfile

## SINOPSE

```
incfile <arquivo.asm>
```

## DESCRIÇÃO

A terceira e última das 3 pontes históricas do asMSX - a única que não
tem nada a ver com BASIC: gera um "<arquivo>.inc" com os bytes do
".bin" já compilado, no formato de "defb" do asMSX, pronto pra OUTRO
arquivo ".asm" incluir com a própria diretiva ".INCLUDE" - reaproveita
o código de máquina de uma rotina já compilada sem recompilar a fonte,
e sem precisar saber o truque de ".INCBIN "arquivo.bin" SKIP 7" pra
pular um cabeçalho MSX-BASIC à mão.

Diferente de "[INCBLOAD]"/"[INCDATA]", "incfile" não é uma macro
Dignified - é um comando próprio (console "incfile arquivo.asm", ou
"goBaDig --incfile arquivo.asm" direto na linha de comando), já que
não produz nenhum código BASIC. Exige que "arquivo.asm" já tenha sido
compilado antes (seu ".bin" precisa existir) - nunca compila nada por
conta própria.

Se o ".bin" tiver o cabeçalho padrão do MSX-BASIC (byte "0xFE" no
início, gerado pela diretiva ".BASIC"), ele é removido automaticamente
antes de escrever o ".inc" - só os bytes da rotina em si. Um ".bin"
sem esse cabeçalho (uma rotina compilada sem ".BASIC", já que nunca
precisou ser carregada direto por um "BLOAD") é usado como está.

# remtags

## SINOPSE

```
##BB:nome=valor
```

## DESCRIÇÃO

Uma remtag é uma linha inteira "##BB:nome=valor" (nome sem distinção de
maiúsculas) que configura a conversão a partir do próprio código-fonte
(.dmx/.dzx/.dzs) - a camada de maior prioridade: vence as opções
persistidas e as flags da linha de comando. Pro lexer é só um
comentário "##". Valor vazio mantém o valor atual; valor inválido
aborta a conversão. "##BB:HELP=true" lista as remtags do dialeto e para.
Uma remtag desconhecida gera o aviso "Remtag not available: NOME".

## REMTAGS

```
EXPORT_FILE    nome/caminho da listagem ASCII (e do binário/relatórios)
ARGUMENTS      flags de conversão do CLI (--initial-line 100 ...)
HELP           true: lista as remtags e para
TK_TOKENIZE    false: para na listagem ASCII, sem gerar o binário
TK_DEL_ASCII   true: apaga a listagem depois de gerar o binário
EM_RUN         true: abre o emulador depois de converter
EM_MACHINE, EM_EXTENSION (nome ou nome:extX), EM_SETTING,
EM_NOTHROTTLE  (MSX) opções do openMSX
SP_MODEL       (Spectrum) 48 ou 128
TK_NAME, TK_FORMAT (tap, tzx, both), TK_AUTORUN (-1 ou 0-9999),
EM_PATH, EM_SETTING   (Spectrum)
BAS2ROM        (MSX) true: dialeto/compilador MSXBAS2ROM
BAS2ROM_ARGS   (MSX) argumentos extras pro msxbas2rom (-x --scc ...)
```

Reconhecidas mas ainda não suportadas (só avisam): TK_LIST, TK_VERBOSE,
EM_MONITOR, EM_VERBOSE; os formatos z80/sna/all do TK_FORMAT são
recusados. Detalhes completos em docs/MANUAL.md ("Remtags").

# installbas2rom

## SINOPSE

```
installbas2rom
goBaDig --install-bas2rom
```

## DESCRIÇÃO

Baixa a release oficial mais recente do MSXBAS2ROM (GitHub) e instala o
executável em "bin/" ao lado do goBaDig. Usado pelos programas .dmx com
"##BB:BAS2ROM=true", que viram uma ROM em vez de um .bmx tokenizado. O
caminho também pode ser configurado na opção BAS2ROM_PATH (painel
Setup > MSX); o goBaDig procura, nesta ordem, BAS2ROM_PATH, bin/ e o
PATH. A referência da linguagem do MSXBAS2ROM está em "man bas2rom".
