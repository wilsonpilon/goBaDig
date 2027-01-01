# examples/zxspectrum/

Exemplos ZX Spectrum Basic Dignified, prontos para compilar com
`goBaDig <arquivo.dzs>`.

- **`hello.dzs`** — `LET`, label (`{again}`) com `GO TO`, primeiro
  marco do módulo.
- **`colours.dzs`** — `BORDER`/`PAPER`/`INK`, `GO SUB`/`RETURN` via
  label.
- **`data.dzs`** — `DECLARE`, `DIM`, `DATA`/`READ`/`RESTORE`, strings.
- **`fn.dzs`** — `DEF FN` numérico, string, sem argumentos e aninhado.
- **`functions.dzs`** — operadores compostos (`+=`, `++`), `FUNC`/
  `.nome()`/`RET` (proto-funções Dignified).
- **`graphics.dzs`** — blocos gráficos (`\80`..`\8F`), UDGs (`%A`..
  `%U`), `POKE USR`. A linha `REMX 1000,32` do original foi omitida:
  **`REMX` ainda não está implementado para ZX Spectrum no goBaDig**
  (confirmado via compilação real; ver `OUTLINE.md`, "REMX com fill
  configurável").
- **`native.dzs`** — `BIN`, statements encadeados por `:`, `LIST`/
  `RUN` com label.
- **`play128.dzs`** — `PLAY`/`SPECTRUM`, tokens exclusivos do 128K.
  Exige a remtag `##BB:SP_MODEL=128` no início do arquivo (sem ela,
  `goBaDig` rejeita com um erro claro).
- **`streams.dzs`** — streams (`OPEN`/`PRINT #`/`CLOSE`), bytes
  literais (`\{XX}`), e um bloco de fita/impressora (`SAVE`/`LOAD`/
  `VERIFY`/`MERGE`/`LPRINT`/`COPY`) deliberadamente não executado no
  fluxo principal.

Adaptados de `badig/examples/zxspectrum/` (referência local do projeto
Python original, não versionada).
