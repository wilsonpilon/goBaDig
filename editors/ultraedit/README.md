# goBaDig for UltraEdit/UEStudio (BASIC for MSX, ZX-81, ZX Spectrum)

Realce de sintaxe para os seis modos de linguagem do goBaDig (Dignified
+ classic de MSX, ZX-81 e ZX Spectrum) via **wordfiles** do UltraEdit/
UEStudio - não um plugin, só destaque de sintaxe por palavra-chave. Ver
`OUTLINE.md`, Bloco 8 ("avaliar viabilidade", item de prioridade
baixa) - esta é a primeira versão de teste, não uma entrega polida.

## O que tem aqui

`wordfiles/gobadig-<dialeto>.uew` - seis arquivos, um por linguagem
(convenção moderna do UltraEdit v15+: um arquivo por linguagem dentro
da pasta `wordfiles`, em vez do antigo `wordfile.txt` único com vários
blocos `/L`). Cada um define:

- Comentário de linha (`##` nos modos Dignified e no Spectrum classic -
  mesma simplificação da gramática de origem -, `'` no MSX classic,
  `REM` no ZX-81 classic) e, só no MSX Dignified, os dois pares de
  comentário de bloco (`''`...`''` e `###`...`###`).
- Delimitador de string (`"`).
- Três grupos de palavras-chave com cor própria: instruções/comandos,
  funções, e operadores-por-nome/booleanos (`AND`/`OR`/`NOT`/`TRUE`/
  `FALSE`/etc.).
- *Folding* de `If`/`EndIf` nos três modos Dignified (que têm blocos
  `IF...ENDIF` de verdade) e de parênteses em todos os seis.

## Como foi feito

O wordfile do UltraEdit não tem um schema formal publicado; a sintaxe
exata usada aqui (linha `/L1"Nome" Nocase Line Comment = ... File
Extensions = ...`, `/Delimiters`, `/Open Fold Strings`/`/Close Fold
Strings`, `/Open Brace Strings`/`/Close Brace Strings`, e o formato
`/C1"Grupo" Colors = <COLORREF decimal> ...` por grupo de palavras) foi
aprendida de um wordfile real e moderno e mantido,
`qlikview.uew` (`github.com/MattFryer/Qlik-UltraEdit`) - usado só como
referência de **formato**, não como conteúdo copiado (as palavras-chave
aqui são as do próprio goBaDig).

`scripts/generate_wordfiles.py` gera os seis `.uew` a partir da mesma
tabela de palavras-chave por dialeto usada no pacote Notepad++ (ver
`editors/notepadpp/`) - rode com `python
editors/ultraedit/scripts/generate_wordfiles.py` a partir da raiz do
repositório para regenerar depois de qualquer mudança.

## Limitações conhecidas do formato (não é um bug deste pacote)

Wordfile é só um destacador por **lista de palavras/delimitadores
fixos**, sem regex nem contexto - as mesmas limitações já documentadas
em `editors/notepadpp/README.md` se aplicam aqui: funções com `$`
(`CHR$`, `STR$`...) são listadas sem o `$`; `REM` como alternativa ao
comentário principal em dialetos que também têm `##`/`'` não é tratado
como comentário de verdade (fica só como palavra-chave); sem
distinção de contexto entre `{label}` (referência) e `nome{...}`
(bloco de loop), por isso sem *folding* de chaves; ZX Spectrum classic
usa o mesmo conjunto de palavras do Dignified, mesma simplificação já
presente na gramática de origem (`editors/vscode/syntaxes/
spectrum-classic.tmLanguage.json`). Sem build/run integrado - use o
"Tool"/comando externo do próprio UltraEdit apontando pro binário
`goBaDig` se quiser compilar de dentro do editor; não incluído aqui
por ora.

## Instalação

1. Copie os seis arquivos de `wordfiles/` para a pasta `wordfiles` da
   sua instalação do UltraEdit/UEStudio (v15 ou mais novo) - geralmente
   `%APPDATA%\IDM Computer Solutions\UltraEdit\wordfiles\` no Windows.
   Reinicie o UltraEdit.
2. Abra um arquivo `.dmx`/`.amx`/`.dzx`/`.azx`/`.dzs`/`.azs` (ou
   variantes `.bad`/`.lmx`/`.asc`/`.dsp`/`.asp`) - a associação de
   extensão vem do próprio arquivo `.uew` (`File Extensions = ...`).

## Testes

Validado só estruturalmente (six arquivos bem formados, CRLF, mesma
sintaxe `/L`/`/C1-3` do wordfile de referência). **Não testado dentro
do UltraEdit de verdade nesta sessão** - pacote de teste inicial, como
pedido; validação visual real fica para quem for testar.
