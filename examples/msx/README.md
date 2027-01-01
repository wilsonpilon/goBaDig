# examples/msx/

Exemplos MSX Basic Dignified, prontos para compilar com `goBaDig
<arquivo.dmx>`.

- **`hello.dmx`** — programa mínimo: `SCREEN`/`COLOR`/`WIDTH`/`CLS`, a
  macro `[?](x,y)` para posicionar texto e um loop de espera de tecla
  via label (`{wait_key}` + `goto`).
- **`defines-and-loop.dmx`** — `define [nome][conteúdo]` com
  placeholder padrão (`[beep]` → `chr$(&h07)`), um loop-label
  (`nome{ ... }`) lendo `inkey$` e `exit` para sair do loop.

## `CGK173` (não incluído)

`badig/examples/msx/` (referência local do projeto Python original, não
versionada) também tem o `CGK173` ("Change Graph Kit", por
Fred Rique/"farique"), uma ferramenta completa e com identidade própria
— não um pequeno programa de demonstração. Por ter copyright e
versionamento próprios, não foi copiado para este repositório; o
projeto upstream está em
`github.com/farique1/Change-Graph-Kit`. Os dois exemplos acima foram
escritos especificamente para cobrir MSX aqui sem esse problema.
