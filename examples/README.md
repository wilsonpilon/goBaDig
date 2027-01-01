# examples/

Programas de exemplo em Basic Dignified, um conjunto por plataforma
(MSX, ZX81, ZX Spectrum), para o usuário final testar o conversor assim
que cada módulo existir. Cada exemplo é descrito aqui e também em
[`docs/MANUAL.md`](../docs/MANUAL.md#6-converter-um-programa-dignified).

**Estado atual**: todas as 3 plataformas têm exemplos reais dentro do
repositório, testados contra o `goBaDig` atual (compilação real, não
só leitura do fonte). Os exemplos partem de
`badig/examples/<plataforma>/` (referência local do projeto Python
original, não versionada — ver `docs/RESOURCES.md`), adaptados onde o
`goBaDig` diverge do conversor Python antigo (remtags obsoletas
removidas, remtags hoje exigidas adicionadas, um recurso ainda não
implementado documentado em vez de copiado).

## [`msx/`](msx/README.md)

Dois exemplos curtos e originais (`hello.dmx`,
`defines-and-loop.dmx`) — o `CGK173` de `badig/examples/msx/` (jogo
completo de terceiros, com copyright e repositório próprios) foi
deliberadamente deixado de fora; ver o README da pasta.

## [`zx81/`](zx81/README.md)

`zx81-intro` (introdução básica) e `mcode-ok` (`remx`/machine code
embutido), adaptados de `badig/examples/zx81/`.

## [`zxspectrum/`](zxspectrum/README.md)

`hello`, `colours`, `data`, `fn`, `functions`, `graphics`, `native`,
`play128`, `streams` — todos os 8 exemplos de
`badig/examples/zxspectrum/`, adaptados onde necessário (ver o README
da pasta para o caso de `graphics`/`REMX` e `play128`/`SP_MODEL`).

## Convenção

Cada exemplo deve vir com:

- o fonte Dignified (`.Dxx`);
- um comentário/cabeçalho curto explicando o que ele demonstra;
- quando aplicável, nota de quais comandos/recursos do dialeto ele
  exercita, para servir também como checklist informal de cobertura.
