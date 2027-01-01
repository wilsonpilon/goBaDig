# Recursos externos (resource/)

Esta página documenta tudo o que deve viver em `resource/` — pasta que
**não é versionada no Git** porque contém material de terceiros (binários,
ROMs, fontes, ferramentas). Cada item abaixo lista: o que é, para que
serve no projeto, onde baixar o original e onde deve ficar dentro de
`resource/` para que o build/testes encontrem o arquivo em outra máquina.

Mantenha esta lista atualizada sempre que um novo recurso externo for
adotado. Se um recurso deixar de ser necessário, mova-o para a seção
"Descontinuados" em vez de apagar a entrada, para preservar o histórico
de decisão.

---

## Emuladores

### EightyOne

- **O que é**: emulador Windows de Sinclair ZX80/ZX81/ZX Spectrum (e
  variantes), usado como alvo de execução do módulo ZX81 e do módulo ZX
  Spectrum.
- **Para que serve**: validar manualmente que os binários gerados
  (`.p`, `.TAP`, `.TZX`, `.Z80`, `.SNA`) carregam e rodam de verdade.
- **Onde baixar**: <https://sourceforge.net/projects/eightyone-sinclair-emulator/>
- **Onde colocar**: `resource/emulators/eightyone/EightyOne.exe` (mais
  os perfis `.ini` que o projeto gerar/usar, ex.
  `eightyone48.ini`/`eightyone128.ini`, já presentes em
  `badig/zxspectrum/*.ini` como referência).
- **Observação**: path default herdado do projeto Python é
  `C:\zeddy\EightyOne.exe` — no Go isso vira uma configuração (SQLite),
  não mais hardcoded.

### openMSX

- **O que é**: emulador multiplataforma de MSX.
- **Para que serve**: alvo de execução do módulo MSX; é o único com
  monitoramento de execução/erro em tempo real (via protocolo stdio).
- **Onde baixar**: <https://openmsx.org/>
- **Onde colocar**: `resource/emulators/openmsx/` (instalação completa,
  conforme a distribuição oficial para o SO de teste).

### Spectaculator

- **O que é**: emulador Windows de ZX Spectrum, alternativa ao EightyOne.
- **Para que serve**: segunda opção de validação manual do módulo ZX
  Spectrum (só carregamento manual verificado até agora).
- **Onde baixar**: site oficial do Spectaculator (busca desta sessão não
  retornou uma URL estável/atual — confirmar o endereço antes de linkar
  em qualquer material publicado). Licença comercial — confirmar termos
  antes de redistribuir qualquer coisa relacionada.
- **Onde colocar**: `resource/emulators/spectaculator/`.

### ZEsarUX

- **O que é**: emulador multiplataforma (Linux/Mac/Windows) de máquinas
  Sinclair — ZX80, **ZX81**, **ZX Spectrum** (48K/128K/+2/+3), QL, Z88,
  Timex TS2068, Sam Coupé e outras. Listagens de terceiros também citam
  suporte a MSX/Amstrad/ColecoVision, **mas isso não está confirmado no
  README do próprio projeto** — verificar antes de depender disso para
  o módulo MSX.
- **Para que serve**: alvo de execução adicional para ZX81 e ZX Spectrum.
  **Ponto mais importante**: tem o **ZRCP** (ZEsarUX Remote Command
  Protocol), uma API via socket TCP (porta default `10000`, habilitada
  com `--enable-remoteprotocol` ou em Settings→Debug) que permite
  controlar o emulador e inspecionar estado remotamente — é um candidato
  real para o recurso de **monitoramento de erro em tempo real mapeado
  de volta para a linha Dignified** nas plataformas Sinclair, algo que
  o EightyOne não oferece (ver `OUTLINE.md`, seção 6, item de
  monitoramento). Merece ser avaliado como alvo prioritário de
  automação para ZX81/Spectrum, não só mais um emulador manual.
- **Viabilidade do ZRCP confirmada em 2026-11-21** (lendo o código-fonte
  em `src/zrcp/remote.c`/`src/debug.c`/`src/expression_parser.c` no
  GitHub — não há documentação oficial do protocolo, só o código e
  exemplos de clientes de terceiros). Detalhe completo da investigação
  e da técnica recomendada (breakpoint em `PC=0008H`, onde ambas as ROMs
  Sinclair reportam erro via `RST 08h`, lendo depois `PPC`/`SUBPPC`
  no Spectrum ou `E_PPC` no ZX81) em `OUTLINE.md`, Bloco 0. Comandos do
  protocolo confirmados: `enable-breakpoints`, `set-breakpoint <n>
  <condição>` (ex.: `set-breakpoint 1 PC=0008H` — **números são
  decimais por padrão, hex exige sufixo `H`/prefixo `0x`/`$`**), `run`
  (bloqueia até o breakpoint disparar, sem notificação assíncrona
  separada), `get-registers`, `read-memory <endereço> <tamanho>`.
  Ressalva: ligar breakpoints custa CPU do host durante toda a execução
  (benchmark do próprio autor no código-fonte), não só no instante do
  disparo — provavelmente irrelevante para rodar um programa de teste,
  mas registrado. **Ainda não testado contra uma instância real do
  ZEsarUX** — só pesquisa de código-fonte até agora.
- **Onde baixar**: <https://github.com/chernandezba/zesarux>
- **Onde colocar**: `resource/emulators/zesarux/`.
- **Licença**: GNU GPL v3.

### fMSX

- **O que é**: emulador de MSX por Marat Fayzullin, multiplataforma
  (Windows/Linux/Mac), um dos emuladores MSX mais antigos e usados.
- **Para que serve**: alvo de execução alternativo ao openMSX para o
  módulo MSX. **Relevância extra**: o formato de fita `.CAS` do MSX (ver
  seção de formatos abaixo) **se origina deste emulador**.
- **Onde baixar**: <https://fms.komkon.org/fMSX/src/fMSX.html> (página
  do autor; confirmar se ainda resolve antes de depender dela — busca
  desta sessão encontrou referências mais recentes apontando para
  `komkon.org/fms/fMSX/`).
- **Onde colocar**: `resource/emulators/fmsx/`.
- **Licença**: segundo a FAQ do próprio autor, "livremente distribuível
  para uso não comercial" — **não é GPL-compatível** (o próprio autor já
  notou isso publicamente). Não redistribuir binários do fMSX dentro
  deste repositório; só documentar onde baixar.

### XZ81 (e sz81, sucessor mantido)

- **O que é**: `xz81` é um emulador ZX81 antigo para Linux/X11, de
  Russell Marks, baseado no `xz80` de Ian Collier — citado
  explicitamente pelo usuário. Não há mais um site/pacote oficial
  estável para ele; a build mais fácil de encontrar hoje é uma versão
  modificada por Michael Minn (compila com `make`).
- **Sucessor ativo**: **sz81**, mesma linhagem (`xz80`/`z81`), é o
  projeto que continua mantido atualmente.
- **Para que serve**: alvo de execução adicional para o módulo ZX81 em
  Linux, cobrindo quem não usa EightyOne/ZEsarUX.
- **Onde baixar**: xz81 (histórico) — ver a página de Michael Minn;
  sz81 (mantido) — <https://sz81.sourceforge.net/>.
- **Onde colocar**: `resource/emulators/xz81/` (ou `resource/emulators/sz81/`
  se optarmos pelo sucessor mantido — recomendado).
- **Licença**: sz81 é GPL v2.

---

## Formatos de mídia/fita/disco suportados (planejado)

Além de TAP/TZX/Z80/SNA (ZX Spectrum, já detalhados no `OUTLINE.md`,
seção 4.3) e `.p` (ZX81, seção 4.2), o usuário pediu suporte explícito
aos formatos abaixo. Nenhum destes é gerado pelo projeto Python original
— são **escopo novo** do goBaDig (registrado também no `OUTLINE.md`,
Blocos 2-4).

### ZX81 — `.81` / `.p81`

- `.81`: dados crus como salvos pela rotina de fita da ROM ZX81, **sem**
  o nome de arquivo — mesmo conteúdo que `.p`, só sem o cabeçalho de
  nome (fonte: nota técnica de formato ZX81, ver referências).
- `.p81`: igual, mas **incluindo** o nome do arquivo; permite guardar
  múltiplos programas no mesmo arquivo.
- `.TZX` também é usado para ZX81 por alguns emuladores (o formato TZX
  tem blocos genéricos reaproveitáveis para fita Sinclair de 16 bits,
  não é exclusivo do Spectrum) — avaliar se vale suportar como alias do
  `.p`/`.81` ou tratar como formato à parte.
- Existe ferramenta de conversão `.P`→`.81` ("P-to-81") no ecossistema
  retro — útil como referência de implementação, não como dependência.

### MSX — `.CAS` / `.DSK`

- **`.CAS`**: captura dos bytes decodificados de uma fita MSX **no
  nível do BIOS** (intercepta as rotinas `TAPION`/`TAPIN`/`TAPOON`/`TAPOUT`),
  não é uma gravação de forma de onda real — por isso não reproduz
  encoding FSK nem protections de fita. **Este formato se origina do
  próprio fMSX** e é amplamente suportado por outros emuladores (ex.
  openMSX). Nenhum CAS do MSX tem relação com o `.CAS` do CoCo
  (`badig/coco/cocotocas.py`) — mesmo nome, formatos totalmente
  diferentes, já observado no `badig/OUTLINE.md` original.
- **`.DSK`**: dump bruto de setores de um disquete formatado MSX-DOS
  (FAT12), ordenado por setor→lado→trilha, **sem** cabeçalho de
  geometria — emuladores inferem o tamanho do disco pelo tamanho do
  arquivo (ex. 720KB = duas faces). Não representa proteções de cópia
  nem disquetes fora do FAT padrão. **Implementado** em
  `internal/platforms/msx/dsk` (`Create`/`Open`/`ListFiles`/
  `AddFile`/`ExtractFile`/`DeleteFile`) — porta direta de
  `E:\msxdiskutil\MSXDisk.pbi`, a reescrita em PureBasic (do próprio
  usuário) do utilitário original em C (`rddsk`/`wrdsk`, Arnold
  Metselaar). Validado contra um disco `.DSK` real (byte a byte,
  extração idêntica aos arquivos soltos de referência). Ver
  `OUTLINE.md`, Bloco 1/Etapa 1 do gerenciador de arquivos, pro
  detalhamento.

### ZX Spectrum — `.DSK` (+3, opcional/tardio)

- Disco de 3" do Spectrum +3 — fora do recorte 48K/128K atual; mantido
  como item opcional de baixa prioridade (ver `OUTLINE.md`, Bloco 10).

Referências consultadas nesta sessão (2026-11-05): wiki
["Emulation related file formats"](https://msx.org/wiki/Emulation_related_file_formats)
do msx.org (CAS/DSK), nota técnica
["O80 and P81 Format"](https://k1.spdns.de/Develop/Projects/zasm/Info/O80%20and%20P81%20Format.txt)
(formato `.81`/`.p81` do ZX81).

---

## Imagens de ROM

### ROM ZX81 (8K)

- **O que é**: imagem da ROM original do ZX81 (ou clone livre
  compatível), necessária apenas se/quando construirmos um emulador Z80
  próprio em Go para destokenizar binários ou validar execução (Bloco 10,
  tardio — ver `OUTLINE.md`).
- **Onde baixar**: confirmar fonte redistribuível antes de usar (ROMs
  originais Sinclair têm direitos autorais; preferir sempre que possível
  uma ROM aberta/clone compatível já usada por projetos de emulação).
- **Onde colocar**: `resource/roms/zx81-rom.bin`.

### ROM ZX Spectrum 48K

- **O que é**: imagem da ROM original de 48K. Usada pelo SkoolKit
  (Python) para simular a rotina real de LOAD — mas **não é mais
  necessária no Go** (desde a `v2.0.0`): como o goBaDig só gera fitas
  com BASIC tokenizado puro, o estado da memória após "LOAD e parar" é
  determinístico a partir dos bytes do programa, sem emulação Z80 nem
  ROM alguma (`internal/platforms/zxspectrum/snapshot.go`). Continua
  listada aqui só por completude histórica, caso um emulador Z80 em Go
  venha a ser útil por outro motivo no futuro.
- **Onde baixar**: idem nota acima sobre direitos autorais — confirmar
  fonte antes de redistribuir qualquer coisa.
- **Onde colocar**: `resource/roms/zxspectrum-48k-rom.bin`.

---

## Fontes (para editores/temas)

### MSX Screen 0 New.ttf / CoCo Lower Clean.ttf

- **O que é**: fontes TrueType que simulam a tela original do MSX/CoCo,
  usadas pelos pacotes Sublime Text originais do projeto Python
  (`<plataforma>/Sublime Package/.../extras/`).
- **Para que serve**: eventual tema/preview fiel ao charset original em
  editores (baixa prioridade, Bloco 10).
- **Onde baixar**: estavam em `badig/msx/Sublime Package/.../extras/` e
  `badig/coco/Sublime Package/.../extras/`, mas `badig/` foi removida
  do disco em 2027-01-01 (v2.4.1) — nunca chegaram a ser copiadas pra
  cá. Se este item for retomado, precisam ser re-obtidas (projeto
  Python original do usuário, fora deste repositório) antes de copiar.
- **Onde colocar**: `resource/fonts/msx-screen0.ttf`.

---

## Ferramentas de conversão / dependências opcionais

### SkoolKit (Python) — SUPERADO, não é mais usado no Go

- **O que é**: pacote Python usado pela versão Python do projeto para
  gerar snapshots Z80/SNA do ZX Spectrum, simulando a rotina de LOAD da
  ROM 48K real via um simulador Z80 completo.
- **Status no Go**: **não é dependência de nada**, nem opcional, desde
  a `v2.0.0` — `TK_FORMAT=z80`/`sna` geram o snapshot nativamente em Go
  (`internal/platforms/zxspectrum/snapshot.go`), sem Python, sem
  SkoolKit, sem emulação Z80: o estado de memória após "LOAD e parar" é
  determinístico a partir dos bytes do programa, porque o goBaDig só
  gera fitas com BASIC tokenizado puro (nunca código de máquina).
  Continua instalado neste ambiente só porque foi usado para **validar**
  a implementação Go (rodado de verdade, gerando snapshots reais de 3
  programas de tamanhos diferentes, comparados byte a byte contra a
  saída do Go — ver `internal/platforms/zxspectrum/snapshot_test.go` e
  `testdata/`), não porque o goBaDig precise dele para funcionar.
- **Onde baixar** (só se for reproduzir essa validação): `pip install
  "skoolkit>=8.10,<11"` (PyPI).

### MSXBAS2ROM

- **O que é**: compilador MSX-BASIC → ROM, de Amaury Carvalho (C++,
  código aberto). Aceita uma listagem ASCII e gera um cartucho `.rom`
  (Plain/ASCII8/ASCII16/Konami/SCC). Sua linguagem acrescenta
  palavras-chave que o MSX-BASIC original não tem (`PLYPLAY`, `TILE`,
  `WRTVRAM`, ...).
- **Para que serve no projeto**: backend de compilação dos `.dmx` com
  a remtag `##BB:BAS2ROM=true`. O goBaDig escreve só a listagem `.amx`
  e roda o `msxbas2rom` nela; a ajuda embutida (`man bas2rom`,
  `Shift+F1`) vem do catálogo de referência do próprio compilador
  (`internal/man/bas2rom_data.go`, gerado por
  `go run ./tools/genbas2romdict` a partir de
  `resource/msxbas2rom/src/application/reference/`).
- **Onde baixar**: <https://github.com/amaurycarvalho/msxbas2rom/releases>
  (binários Windows/Linux/macOS). O próprio goBaDig baixa a release
  mais recente: botão no painel `Setup > MSX`, comando `installbas2rom`
  ou `goBaDig --install-bas2rom`.
- **Onde colocar**: o executável em `bin/msxbas2rom(.exe)` ao lado do
  goBaDig (ou o caminho na opção `BAS2ROM_PATH`, ou no `PATH`). O
  código-fonte do projeto em `resource/msxbas2rom/` é só material de
  estudo - não faz parte do goBaDig nem é necessário para usá-lo; só
  serve para regenerar a ajuda embutida com `tools/genbas2romdict`.

---

## Projetos próprios do usuário (reaproveitáveis, não públicos)

Citados pelo usuário em 2026-11-05 como material já construído em
outros locais, fora deste repositório. **Nenhum foi lido ou localizado
nesta sessão** — os caminhos/links ficam para quando o trabalho que os
usa for de fato começar (ver `OUTLINE.md`, seção 10.7 e Blocos 5-7).
Não invente caminhos aqui; peça ao usuário quando chegar a hora.

### fwMSX

- **O que é**: projeto próprio do usuário com material de referência do
  MSX Basic já construído.
- **Para que serve**: fonte de conteúdo para o manual de sintaxe MSX
  embutido no sistema de ajuda (`--man` da CLI e visualizador de manual
  da TUI/GUI — ver `OUTLINE.md`, seção 10.7).
- **Onde obter**: a confirmar com o usuário.

### go81

- **O que é**: projeto próprio do usuário, equivalente ao `fwMSX` para
  ZX81.
- **Para que serve**: fonte de conteúdo para o manual de sintaxe ZX81
  embutido.
- **Onde obter**: a confirmar com o usuário.

### paleobasic

- **O que é**: projeto próprio do usuário que contém, entre outras
  coisas, uma implementação do Norton Editor 2.0.
- **Para que serve**: referência/base para o editor próprio mencionado
  no `OUTLINE.md` (seção 10.6, item 3) — **fora de escopo de
  implementação por enquanto**, só registrado aqui.
- **Onde obter**: a confirmar com o usuário.

### msxide

- **O que é**: projeto próprio do usuário com um clone do Norton Editor
  2.0 **para TUI** e um editor **GUI** com as mesmas teclas/funções do
  NE2.
- **Para que serve**: mesma observação do `paleobasic` acima — base
  real para quando o editor próprio for retomado, não um recurso a
  integrar agora.
- **Onde obter**: a confirmar com o usuário.

---

## Material do projeto Python original (`badig/`) — **removido em 2027-01-01**

O diretório `badig/` (projeto Python original + extensões ZX81/ZXSpectrum
do usuário) existiu **só localmente, em disco, como referência** de
arquitetura, especificação de dialeto e oráculo de testes (golden
vectors) — nunca foi um "recurso externo" no sentido desta página, e
também **nunca foi parte do histórico do Git deste repositório**
(estava listado em `.gitignore` desde 2026-11-05, decisão do usuário,
para evitar que um `git add` amplo o incluísse por engano).

**Removido do disco em 2027-01-01** (`v2.4.1`), depois de uma auditoria
completa (`OUTLINE.md`, Bloco FREE) confirmar que nenhuma parte do
código do goBaDig depende mais dele — o último gap real (`remx`/`REMX`
como diretiva Dignified, ZX81 e ZX Spectrum) foi fechado na mesma
sessão. O único dialeto do projeto original nunca portado é o CoCo
(fora de escopo, decisão do usuário — ver `OUTLINE.md`, seção 1);
nenhum outro material de `badig/` ficou sem equivalente versionado
neste repositório (documentação substituída pelos próprios docs do
goBaDig, golden vectors copiados em `docs/golden-vectors/`, exemplos
reais copiados em `examples/`). As referências a `badig/` que
permanecem no resto deste documento e em outros docs do projeto são
**histórico** — onde cada coisa veio, não onde procurá-la agora.

---

## Descontinuados

_(nenhum item ainda)_
