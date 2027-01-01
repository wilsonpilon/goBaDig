# A linguagem Basic Dignified

> Referência formal da linguagem **Dignified** em si (sintaxe, semântica,
> diferenças por dialeto) — não de opções de linha de comando, remtags ou
> fluxo de compilação. Para isso, ver `docs/MANUAL.md` (seções 5 e 6) e o
> catálogo de opções (`internal/options`). Para instalar e rodar o
> `goBaDig`, ver `docs/INSTALLATION.md`.
>
> Este documento substitui `badig/documentation/BASIC_DIGNIFIED.md` (a
> cópia de referência do projeto Python original, local, não versionada
> — ver `docs/RESOURCES.md`) como fonte de verdade da linguagem para o
> goBaDig. Aquele arquivo tem conflitos de merge nunca resolvidos entre
> duas branches antigas (ZX81 vs. ZX Spectrum) e descreve o **CoCo**,
> dialeto que o goBaDig nunca portou — tratado como obsoleto por este
> texto, não reescrito linha a linha.

A linguagem Dignified é a mesma nas três plataformas que o goBaDig
suporta hoje — **MSX**, **ZX81** e **ZX Spectrum** — com um núcleo comum
(labels, defines, variáveis de nome longo, proto-funções, separação de
linha, comentários, toggles, include, booleanos, operadores compostos) e
extensões específicas por dialeto, descritas em cada seção.

## Sumário

1. [Extensões de arquivo](#1-extensões-de-arquivo)
2. [Convenções gerais](#2-convenções-gerais)
3. [Labels](#3-labels)
4. [Defines](#4-defines)
5. [Variáveis de nome longo](#5-variáveis-de-nome-longo)
6. [Proto-funções (`func`/`ret`)](#6-proto-funções-funcret)
7. [Separação de linha](#7-separação-de-linha)
8. [Comentários exclusivos e toggles](#8-comentários-exclusivos-e-toggles)
9. [Include](#9-include)
10. [`true`/`false` e operadores compostos](#10-truefalse-e-operadores-compostos)
11. [O macro de posicionamento `[?](x,y)`](#11-o-macro-de-posicionamento-xy)
12. [Extensões específicas do MSX](#12-extensões-específicas-do-msx)
13. [Extensões específicas do ZX81](#13-extensões-específicas-do-zx81)
14. [Extensões específicas do ZX Spectrum](#14-extensões-específicas-do-zx-spectrum)

---

## 1. Extensões de arquivo

| Plataforma | Dignified | Classic ASCII | Binário tokenizado | Listagem do tokenizer |
| :-: | :-: | :-: | :-: | :-: |
| MSX | `.dmx` | `.amx` | `.bmx` | `.lmx` |
| ZX81 | `.dzx` | `.azx` | `.p` | — |
| ZX Spectrum | `.dzs` (`.dsp` legado) | `.azs` (`.asp` legado) | `.tap`, `.tzx`, `.z80`, `.sna` | — |

`.z80`/`.sna` são **snapshots de memória** (estado RAM+CPU após o
`LOAD`), não fitas — só valem para o modelo 48K, gerados nativamente em
Go desde a `v2.0.0` (ver `docs/MANUAL.md`, seção 6, "Snapshots Z80/SNA
nativos"). O `goBaDig` escolhe o dialeto automaticamente pela extensão
do arquivo — nenhuma flag `-id` é necessária.

## 2. Convenções gerais

- Ao contrário dos Basics clássicos, instruções, funções e variáveis no
  Dignified devem ser **separadas por espaço** de caracteres
  alfanuméricos, como em linguagens modernas. O destaque de sintaxe do
  WibEdit e dos editores externos reflete isso.
- O código Dignified deve terminar com uma **linha em branco**.
- Indentação é recomendada para legibilidade; pode usar TABs ou espaços
  (espaços são recomendados). Ao indentar com TAB, use a opção
  `TAB_SIZE`/`--tab-size <n>` para o tamanho do TAB em colunas, usado no
  apontamento de erro.
- Linhas em branco são removidas, exceto dentro de um **bloco de
  comentário** `''`. Espaços são removidos do início e fim de cada linha.
- `x` e `or` nunca são colados (evita formar `xor` por acidente), e um
  número hexadecimal seguido de uma palavra começando em `a`-`f` também
  mantém o espaço — mesmo que `STRIP_SPACES` esteja ligado.
- `:` duplicados (separador de instrução clássico) são removidos.

```basic
declare counter:c

for c = 1 to 10
    [?](c, 0) c
next c
```

```console
goBaDig exemplo.dmx
```

## 3. Labels

Labels substituem números de linha como alvo de desvio, já que o
Dignified não os usa.

- Escritos entre chaves: `{nome}`. Podem ficar **sozinhos** numa linha
  (recebem o fluxo) ou numa instrução de desvio (`goto {nome}`, `gosub
  {nome}`, etc.), apontando para a linha correspondente.
- Só podem ter letras, números e `_`; não podem ser só números nem
  começar com número. `{@}` é um label especial que aponta para a
  **própria linha**.
- **Loop labels** criam um laço fechado conciso: abertos com `nome{` e
  fechados com `}`. A abertura funciona como um label comum; o
  fechamento volta o fluxo para a abertura. `exit` sai do loop label,
  indo para a linha seguinte ao fechamento. Loop labels podem ser
  aninhados.
- Labels com nome inválido, duplicados, apontando para um label
  inexistente ou loop labels não fechados são erro de compilação.

```basic
{start}
print "press A to toggle"
if inkey$ <> "A" then goto {@}
loop{
    a$ = inkey$
    print "press B to exit"
    if a$ = "A" then goto {start}
    if a$ = "B" then exit
}
end
```

```basic
10 PRINT "press A to toggle"
20 IF INKEY$<>"A" THEN GOTO 20
30 A$=INKEY$
40 PRINT "press B to exit"
50 IF A$="A" THEN GOTO 10
60 IF A$="B" THEN GOTO 80
70 GOTO 30
80 END
```

## 4. Defines

Criam aliases de texto, substituídos na conversão.

- `define [nome][conteúdo]` — vários na mesma linha, separados por
  vírgula: `define [n1][c1],[n2][c2]`.
- O nome só pode ter letras, números e `_`; não pode ser só número nem
  começar com número.
- Uma **variável de define** é criada com `[]` dentro do `conteúdo`:
  substituída por um argumento entre parênteses depois do nome usado no
  código. Conteúdo dentro do `[]` vira **valor padrão** se nenhum
  argumento for dado.

```basic
define [pk][poke 100,[10]]

[pk](30)
[pk]
```

`[pk](30)` vira `poke 100,30`; `[pk]` sozinho vira `poke 100,10`.
Defines podem ser usados como variável de outros defines. Defines
duplicados são erro.

## 5. Variáveis de nome longo

Nomes com 3+ caracteres (letras, números, `_`; não só números, não
começando com número; case-insensitive) são convertidos para um alias
curto na saída. **A forma de alocação varia por dialeto**:

| Dialeto | Alocação automática | Atribuição explícita |
| --- | --- | --- |
| MSX | 2 letras, descendente de `ZZ` a `AA` (nunca 1 letra nem letra+número) | `declare nome:ab` |
| ZX81 | 1 letra, descendente de `Z` a `A` (mantém `$` em strings) | `declare nome:c` |
| ZX Spectrum | escalares numéricos mantêm o **nome longo nativo**; strings/arrays/controles `FOR`/`NEXT` precisam de **1 letra** | `declare nome:n` (obrigatório para os casos que precisam de alias) |

Em todos os dialetos: cada nome longo recebe o mesmo alias
independente do tipo (`variavel` e `variavel$` recebem o mesmo alias
base). `declare nome1:a1,nome2:a2` aceita vários na mesma linha,
separados por vírgula. `declare` também **reserva** aliases curtos
(`declare zz,xv` impede que sejam atribuídos automaticamente) — aliases
de 1 letra não podem ser reservados (nem precisam).

Variáveis declaradas não podem usar caractere de tipo explícito (`$%!#`)
— o tipo é inferido do uso. Um `~` antes do nome mantém o **nome longo**
na saída (não disponível no ZX81). Palavras reservadas do Basic clássico
não devem ser usadas como nome de variável.

```basic
declare food:fd, drink:dk

if food$ = "cake" and drink = 3 then end
result$ = "belly full"
~sleep = 10
print result$
```

```basic
10 IF FD$="cake" AND DK=3 THEN END
20 ZZ$="belly full"
30 SLEEP=10
40 PRINT ZZ$
```

No **ZX Spectrum**, underscores em nomes de variável também exigem
`declare` explícito — não são silenciosamente removidos, diferente de
MSX/ZX81.

## 6. Proto-funções (`func`/`ret`)

Açúcar sintático sobre `GOSUB`/`RETURN` — **não** são closures nem o
`DEF FN` nativo do Spectrum (esse é outro recurso, ver seção 14).

- Definidas com `func .nome(arg1, arg2, ...)`, terminadas com `ret`.
  Nome com letras, números e `_`; não só números, não começando com
  número.
- Argumentos podem ter **valor padrão**: `func .soma(a, b=10)`. `ret`
  pode ter **variáveis de retorno**: `ret a, b`.
- Chamadas: `.nome(args)`, opcionalmente atribuídas (`v1, v2 =
  .nome(args)`), separáveis por `:`, podem vir depois de `THEN`/`ELSE`.
- Uma chamada pode usar **menos** argumentos/retornos que a definição
  (o excesso é ignorado), nunca mais.
- Só pode haver **um** `ret` por função (marca o fim da definição); um
  `RETURN` comum pode sair de outro ponto, mas sem variáveis.
- Não há variáveis locais — simule com nomes únicos por função.
  Definições `func` não desviam o fluxo sozinhas: devem ficar num
  trecho inalcançável do programa (ex.: depois de um `end`).

```basic
letter$ = .upper("a")
print letter$
end
func .upper(up$)
    ch = asc(up$) - 32
ret chr$(ch)
```

```basic
10 UP$="a":GOSUB 40:ZZ$=CHR$(CH)
20 PRINT ZZ$
30 END
40 CH=ASC(UP$)-32
50 RETURN
```

No **ZX Spectrum**, `FUNC`/`RET` baixa para `GO SUB`/`RETURN` com
atribuições `LET`, usando variáveis globais — mesma limitação de
recursão/escopo das outras plataformas.

## 7. Separação de linha

- `:` no fim de uma linha junta com a próxima; no início, junta com a
  anterior — é **mantido** na saída (mesmo papel que em Basics
  clássicos).
- `_` no fim de uma linha junta com a próxima e é **removido** na
  saída — útil para quebrar `IF THEN ELSE` ou qualquer comando que
  precise ficar numa única linha convertida. Deve ficar separado do
  último caractere se este for alfanumérico; não funciona ao fim de
  comentários ou aspas abertas.
- Aspas podem ser unidas simplesmente concatenando-as, mesmo entre
  linhas: `PRINT "Hello " "word"`.
- `endif` marca visualmente o fim de um `IF` multi-linha, mas é
  **removido sem processamento** — puramente cosmético. Prefira
  indentação para delimitar blocos `IF`.
- Números logo após um `_` ou `:` no início da próxima linha são
  preservados.

```basic
if a$ = "" then _
    for f = 1 to 10:
        [?](1,1) f:
    next
    :[?](1,3) "All "
              "done."
    :end
endif
```

```basic
10 IF A$="" THEN FOR F=1 TO 10:LOCATE 1,1:? F:NEXT:LOCATE 1,3:? "All done.":END
```

## 8. Comentários exclusivos e toggles

- `##` remove o resto da linha na conversão. `REM`/`'` são mantidos.
- Blocos: `''`...`''` mantém o texto; `###`...`###` remove.
- **Line toggles**: `#nome` marca um trecho a ser removido por padrão.
  `keep #a #b` (antes do trecho) preserva os toggles nomeados; `keep`
  aceita zero, um ou mais nomes, separados por espaço. `#all` mantém
  tudo, `#none` remove tudo (se ambos aparecem, `#none` vence).
  Toggles no início de linha (`#a print "..."`) afetam só aquela linha;
  sozinhos numa linha, marcam início/fim de um bloco (como um
  comentário de bloco). Blocos de toggle podem ser aninhados, mas não
  entrelaçados. Toggles não fechados geram aviso.

```basic
keep #b
#a print "this will not be converted"
#b print "this will be converted"
print "this also will be converted"
#c
print "This will not be converted"
print "And neither will this"
#c
```

```basic
10 PRINT "this will be converted"
20 PRINT "this also will be converted"
```

No **ZX Spectrum**, use `REM` para comentário — o apóstrofo `'` é um
separador de nova linha do `PRINT`, não um comentário, como nos outros
dialetos.

## 9. Include

`include "arquivo.bad"` insere o conteúdo do arquivo referenciado
exatamente onde o comando aparece — pode ter linhas unidas com `:`/`_`
antes ou depois.

- Cada arquivo incluído tem **namespace separado**: toggles, funções,
  labels e defines podem repetir definições entre arquivos sem
  conflito.
- Nomes longos recebem aliases curtos **independentes** por arquivo,
  mas não podem repetir a mesma **declaração** (`declare`) entre
  arquivos incluídos. Nomes reservados (longos ou curtos) também são
  independentes por include.
- Como Basics clássicos não têm namespace, variáveis hardcoded (aliases
  curtos usados diretamente) podem colidir entre arquivos — um aviso é
  emitido se isso acontecer.

```basic
print "This is the main file."
'
include "help.dmx"
'
print "This is the main file again."
```

```basic
10 PRINT "This is the main file."
20 '
30 PRINT "this is a helper code."
40 PRINT "Saved on another file."
50 '
60 PRINT "This is the main file again."
```

## 10. `true`/`false` e operadores compostos

- `true`/`false` em variáveis numéricas convertem para `-1`/`0` em
  **MSX e ZX81**, tratáveis como booleanos em `IF`s e com `NOT`. No
  **ZX Spectrum**, `TRUE` vira `1` e `FALSE` vira `0` — semântica
  lógica nativa do Sinclair, não a convenção `-1` do MSX/ZX81.
- Operadores **shorthand**/**compostos** (`++`, `--`, `+=`, `-=`, `*=`,
  `/=`, `^=`) convertem para a operação clássica equivalente.

```basic
var1++ :var2--
var3 += 20 :var4 -= 10
```

```basic
10 ZZ=ZZ+1:ZY=ZY-1
20 ZX=ZX+20:ZW=ZW-10
```

No **ZX Spectrum**, `LET` implícito e compostos escalares são
suportados, com o operando direito entre parênteses para preservar
precedência. Strings só aceitam `+=`; alvos compostos em array/slice
são rejeitados em vez de avaliados duas vezes.

## 11. O macro de posicionamento `[?](x,y)`

Define embutido (não precisa ser declarado) que expande para a forma de
posicionamento nativa de cada plataforma:

| Dialeto | Expansão | Ordem dos argumentos |
| --- | --- | --- |
| MSX | `LOCATE x,y:PRINT` (ou `?`, conforme `CONVERT_PRINT`) | `x, y` (coluna, linha) |
| ZX81 | `PRINT AT row,column;` | `row, column` |
| ZX Spectrum | `PRINT AT row,column;` | `row, column` (atenção: ordem invertida em relação ao `LOCATE x,y` do MSX) |

Sem argumentos, usa `0,0`. No MSX, com um argumento só `x` vira `x,0`;
sem `x` (só `y`) vira `0,y`; se ambos os termos forem um único número
cada, o resultado é `32 * y + x`; se um termo não for um número simples,
a fórmula literal `32*(y)+(x)` é usada; `:` ou quebra de linha depois
não adiciona `,` no fim.

```basic
message$ = "ZX-81"
print at 10,5; message$
```

```basic
30 a$="ZX-81"
40 print at 10,5;a$
```

## 12. Extensões específicas do MSX

- **Tradução Unicode→ASCII** (`TRANSLATE_UNICODE`/`-tr`): um conjunto de
  caracteres Unicode aproxima visualmente os gráficos/acentos do
  charset MSX; a conversão troca cada um pelo byte MSX correspondente.
  Sem efeito se o arquivo não usar `UTF-8`.
- **Assembly ASMSX** (`.asm` ao lado do `.dmx`, desde a `v1.50.0`):
  `compile arquivo.asm` delega para o compilador externo **asMSX**
  (GPLv3). Três pontes de volta ao BASIC:
  - `[INCBLOAD]("arquivo.asm")` — expande para `BLOAD"ARQUIVO.BIN":
    DEFUSR=&Hxxxx`, endereço descoberto automaticamente a partir do
    `.asm` compilado.
  - `[INCDATA]("arquivo.asm")` — embute os bytes da rotina via
    `DATA`/`READ`/`POKE`, sem precisar de um `.bin` externo em tempo de
    execução.
  - `incfile <arquivo.asm>` — gera um `.inc` reaproveitável por
    **outro** `.asm`, no formato `defb` do asMSX.

  Detalhamento completo em `docs/MANUAL.md` (seção 6) e `--man
  incbload`/`incdata`/`incfile`/`asmsx`.
- **MSXBAS2ROM** (`##BB:BAS2ROM=true`, desde a `v1.74.0`): liga um
  dialeto de compilador externo que gera `.rom` em vez de `.bmx`, com
  palavras-chave adicionais (`PLYPLAY`, `TILE`, `WRTVRAM`, ...). Ver
  `docs/MANUAL.md`, seção 6, e `man bas2rom`.
- **`TK_LIST`** (remtag, desde a `v2.0.0`): gera um `.lmx`, listagem do
  tokenizer byte a byte ao lado de cada linha-fonte (depuração, não
  afeta a conversão).

## 13. Extensões específicas do ZX81

- **Escapes de byte literal**: `\{XX}` (dois dígitos hexadecimais,
  maiúsculo ou minúsculo) em código, strings e `REM` insere exatamente
  um byte — não é um label Dignified. Um número imediatamente seguido
  de `\{7E}` usa bytes de ponto flutuante explícitos em vez do valor
  calculado (forneça o marcador e os cinco bytes de valor:
  `0\{7E}\{81}\{00}\{00}\{00}\{00}`).
- **Aspas duplicadas** (`""`) ou barra invertida + aspas dentro de uma
  string imprimem o caractere de aspas do ZX81 (código `192`). A forma
  recomendada em listagens é a aspas duplicada.
- **Gráficos 2×2**: `\XY` (dois caracteres após a barra invertida, ex.
  `\::` para bloco sólido, `\##` para "checkerboard") desenham um padrão
  gráfico 2×2; `%` antes de uma letra/pontuação exibe em vídeo inverso
  (`%A`, `%$`). Ver a tabela completa e a referência visual em
  `docs/MANUAL.md` ou no `--man` embutido.
- **`remx <linha>,<contagem>[,<byte>]`**: cria uma linha `REM` de
  `<contagem>` bytes (até 49152), preenchida por padrão com o caractere
  `"0"`, num número de linha absoluto fixo — usado para reservar espaço
  para código de máquina via `POKE`.
- A alocação de variável de 1 letra (seção 5) e a inserção automática de
  `LET` (o ZX81 clássico não tem atribuição nua) são específicas deste
  dialeto.
- A tabela `-tr` de tradução Unicode **não existe** para o ZX81 — use os
  escapes ASCII acima diretamente no fonte.

```basic
declare routine:h, address:a

cls
print "LOADING MACHINE CODE..."
routine$ = "3E34D73E30D7C9"
address = 16514
for i = 1 to len routine$ step 2
    poke address, 16 * (code routine$(i) - 28) + code routine$(i + 1) - 28
    address = address + 1
next i
```

Exemplos completos (`zx81-intro`, `mcode-ok`) estão em
`badig/examples/zx81/` (referência local, não versionada) até os
exemplos Go-nativos existirem em `examples/zx81/` (ver
`examples/README.md`).

## 14. Extensões específicas do ZX Spectrum

- **Blocos gráficos e UDGs**: em strings e `REM`, `\XX` (dois dígitos
  hex, códigos `80`-`8F`) seleciona um dos 16 blocos gráficos; `%A` a
  `%U` seleciona uma das 21 UDGs (*user-defined graphics*, letras `A` a
  `U`). `%%` é um `%` literal; `\\` é uma barra invertida literal. A
  tokenização grava o **byte único** do Spectrum, não os caracteres do
  escape — apenas notação do Suite, não comandos adicionais do ROM
  Sinclair.
- **Bytes literais exatos**: `\{XX}` (dois dígitos hex, `00`-`FF`) em
  strings, `REM`/`REMX` e diretamente no corpo BASIC emite exatamente
  um byte — ao contrário de `\XX`, não se limita a códigos
  gráficos/UDG. Inserção crua de nível avançado: bytes de
  controle/token podem alterar o comportamento de parsing/exibição.
- **`REMX <linha>,<n>[,<c>]`**: diretiva Dignified (não uma instrução
  Sinclair) que insere uma `REM` numerada com `n` cópias do byte/
  caractere `c` (padrão: caractere `'0'`). Usada para reservar espaço
  de dados/código de máquina numa linha absoluta, sem renumerar o
  resto do programa. Pode exceder o limite comum de 256 caracteres por
  linha-fonte (até o limite real do programa/fita).
- **`DEF FN`/`FN` nativo**: recurso Sinclair real (não proto-função do
  Dignified), com nomes/parâmetros de 1 letra e `$` opcional — ver
  `badig/documentation/ZX_SPECTRUM.md` (referência local) para o
  detalhamento dos slots de parâmetro do ROM.
- **Modelo 128K** (`##BB:SP_MODEL=128`, remtag - não há flag de linha
  de comando equivalente): liga os tokens nativos `SPECTRUM`/`PLAY`.
  Snapshots `.z80`/`.sna` só valem no 48K.
- Alocação de variável "nome nativo + 1 letra por categoria" (seção 5)
  é específica deste dialeto.

```basic
print "\80\8F%A%U"
print "literal %%A and \\80"
```

A primeira linha imprime os códigos 128, 143, 144 e 164; a segunda
imprime o texto literal `%A` e `\80`.
