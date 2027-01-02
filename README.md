# goBaDig

[![VS Code Marketplace](https://img.shields.io/badge/VS%20Code-instalar%20a%20extens%C3%A3o-007ACC?logo=visualstudiocode&logoColor=white)](https://marketplace.visualstudio.com/items?itemName=WilsonPilon.gobadig-editor)

Extensão para VS Code (MSX/ZX81/ZX Spectrum) na loja oficial:
**[marketplace.visualstudio.com/items?itemName=WilsonPilon.gobadig-editor](https://marketplace.visualstudio.com/items?itemName=WilsonPilon.gobadig-editor)**

**Basic Dignified Suite, reescrita em Go**: ferramentas para escrever
e converter BASIC Dignified para **MSX**, **ZX81** e **ZX Spectrum**.
O programa oferece linha de comando (CLI), interface de terminal (TUI)
e interface gráfica (GUI).

> **Estado: `v2.5.0` — 2 de janeiro de 2027.** A conversão pelas três
> plataformas está disponível no CLI, na TUI e na GUI, com as
> **remtags** (`##BB:nome=valor`) do original e o suporte ao
> **MSXBAS2ROM** (compila para ROM). A GUI está completa (Bloco 7
> fechado): gerenciador de arquivos e um editor integrado com busca,
> blocos, autocomplete, impressão/PDF, manual embutido, outline,
> segunda janela, erros de compilação apontando a linha e execução em
> emulador. Desde então, o bloco **FREE** removeu a última dependência
> do código Python original e fechou vários itens de backlog (polimento
> da TUI, pacote de documentação/exemplos, correção do `##BB:REMX`,
> aviso de `define` sem argumento). Em andamento: monitoramento de
> erro de execução em tempo real no openMSX (`EM_MONITOR`) — o
> mecanismo (breakpoint em `0x406F`) já foi validado ao vivo numa
> máquina real, mas a captura automática das respostas do protocolo de
> controle ainda está bloqueada por um problema de redirecionamento de
> I/O no Windows ainda não resolvido; veja o [`OUTLINE.md`](OUTLINE.md)
> para o estado detalhado.

## O que é

**Basic Dignified** é uma forma de programar os BASICs clássicos de
computadores de 8 bits num paradigma moderno: sem números de linha,
com labels, indentação, macros (`DEFINE`), arquivos incluídos
(`INCLUDE`), nomes de variável longos, uma espécie de função
(`FUNC`/`RET`), operadores compostos, `TRUE`/`FALSE`, caracteres
gráficos via Unicode (onde suportado) e muito mais — mantendo a sintaxe
o mais próxima possível do BASIC original, para que a curva de
aprendizado seja praticamente zero. A conversão gera a listagem clássica
numerada e, quando possível, o binário tokenizado pronto para rodar num
emulador.

Este projeto é uma **reescrita em Go** da suite original
([Basic Dignified Suite](#créditos), de Farique, em Python), ampliando
seus recursos e empacotando tudo como um **executável único**, sem
depender de Python/venv para o caminho principal. O suporte a **CoCo**
(Color Computer) do projeto original **não** foi trazido para o goBaDig.

## Plataformas suportadas

| Plataforma | Fonte Dignified | Listagem BASIC | Saída tokenizada |
| :-- | :-- | :-- | :-- |
| MSX | `.dmx` | `.amx` | `.bmx` |
| ZX81 | `.dzx` | `.azx` | `.p` |
| ZX Spectrum | `.dzs` | `.azs` | `.tap` |

Os emuladores são instalados à parte. Consulte
[`docs/RESOURCES.md`](docs/RESOURCES.md) para plataformas, formatos e
recursos externos.

## Começar

Baixe o pacote da [release `v1.77.0`](https://github.com/wilsonpilon/goBaDig/releases/tag/v1.77.0),
extraia o ZIP e execute `goBaDig.exe`. O pacote Windows não precisa de
Python; para abrir programas em um emulador, instale também o emulador
da plataforma e configure-o conforme o manual.

```text
goBaDig programa.dmx       # compila um fonte Dignified
goBaDig --execute programa.dmx
goBaDig --tui               # interface de terminal
goBaDig --gui               # interface gráfica
goBaDig --cli               # console interativo
goBaDig --help
```

Troque a extensão do exemplo conforme o dialeto (`.dzx` ou `.dzs`). A
opção `--execute` compila e inicia o emulador configurado. Veja
[`docs/MANUAL.md`](docs/MANUAL.md) para instalação, configuração,
compilação e opções disponíveis.

## O que já está disponível

- **CLI e console interativo**: compilar os três dialetos, ajustar
  configurações e, quando há emulador instalado, executar o programa.
- **TUI**: gerenciador de arquivos de dois painéis, editor WibEdit com
  realce de sintaxe, autocomplete e manual BASIC integrado; também
  compila e executa programas.
- **GUI**: gerenciador de arquivos com operações de projeto e
  compilação, e editor integrado com realce de sintaxe, busca,
  substituição, operações de bloco, autocomplete, impressão/PDF,
  manual embutido (`F1`/`Shift+F1`), outline, segunda janela, erros de
  compilação apontando a linha e botão de emulador; painéis de
  configuração com escopo de projeto.
- **Remtags** (`##BB:nome=valor`) no código-fonte: exportar com outro
  nome, passar flags de conversão, controlar a tokenização e o
  emulador (`EXPORT_FILE`, `ARGUMENTS`, `TK_*`, `EM_*`, `SP_*`...).
- **MSXBAS2ROM**: com `##BB:BAS2ROM=true` o `.dmx` aceita as
  palavras-chave desse compilador (com destaque, autocomplete e ajuda
  embutida) e é compilado para uma **ROM** pelo `msxbas2rom`, que o
  goBaDig pode baixar para você.
- **Sem dependência de Python** para usar o conversor. Emuladores são
  opcionais e externos.

## Ferramentas e tecnologias usadas

O projeto é escrito em [Go](https://go.dev/), usa SQLite para guardar
configurações e temas, [tview/tcell](https://github.com/rivo/tview)
na TUI e [Fyne](https://fyne.io/) na GUI. O código-fonte e as instruções
para compilar estão no repositório.

## Capturas de tela

### TUI — gerenciador de arquivos e editor

| Gerenciador de arquivos | Editor WibEdit |
| :-- | :-- |
| ![Gerenciador de arquivos da TUI](images/tui-file-manager.png) | ![Editor WibEdit na TUI](images/tui-editor.png) |

### GUI — gerenciador de arquivos e editor

| Gerenciador de arquivos | Editor |
| :-- | :-- |
| ![Gerenciador de arquivos da GUI](images/gui-file-manager.png) | ![Editor da GUI](images/gui-editor.png) |

## Documentação

- [`OUTLINE.md`](OUTLINE.md) — arquitetura e próximos passos do projeto.
- [`docs/INSTALLATION.md`](docs/INSTALLATION.md) — instalação (binário pronto ou a partir do código-fonte).
- [`docs/MANUAL.md`](docs/MANUAL.md) — execução, conversão e integração com editores.
- [`docs/BASIC_DIGNIFIED.md`](docs/BASIC_DIGNIFIED.md) — referência completa da linguagem Dignified.
- [`docs/RESOURCES.md`](docs/RESOURCES.md) — recursos externos e emuladores.
- [`docs/BACKLOG.md`](docs/BACKLOG.md) — itens candidatos a issues no GitHub.
- [`CHANGELOG.md`](CHANGELOG.md) — histórico de versões.
- [`examples/`](examples/README.md) — estrutura dos exemplos por plataforma.

## Créditos

- **Basic Dignified Suite** original, conceito e implementação MSX/CoCo:
  [Farique](https://github.com/farique1/basic-dignified).
- Extensões **ZX81** e **ZX Spectrum**, e esta reescrita em Go: Wilson Pilon.

## Licença

[GNU GPL v3](LICENSE), herdada do projeto original.

---

> Basic Dignified é oferecido como está, sem garantias. Use por sua
> conta e risco.

---

![Wilson Hacker](./images/Wilson-Hacker-Small.png)

## ⚠️ Manifesto do Repositório: Projetos Estritamente Pessoais ⚠️

> *Se você tropeçou neste GitHub ou site, saiba que provavelmente foi por acidente, já que eu não faço a menor questão de divulgar o que construo por aqui.*

Este espaço é o meu **asilo digital**. Aqui você vai encontrar uma coleção caótica de utilitários, ferramentas, linguagens, jogos e remakes voltados para MSX, ZX-81, ZX-Spectrum e IBM-PC clássico. Antes que você comece a analisar o código ou tentar rodar alguma coisa, vamos deixar as expectativas bem alinhadas:

* 🛑 **Inutilidade Pública:** Estes projetos são de cunho estritamente pessoal. Em momento algum a minha ideia foi criar algo inovador, revolucionário ou "útil de verdade" para a humanidade. Eles existem única e exclusivamente porque me interessam.

* 🤷‍♂️ **Garantia Zero (As-Is):** Se, por algum milagre, você achar algo útil no meio disso tudo, sinta-se à vontade para usar, clonar ou modificar. Mas fique avisado: **não há absolutamente nenhuma garantia**. Se rodar, ótimo. Se queimar a sua máquina, o problema é seu.

* 🤖 **Código, IA e Terapia:** Não tenho a menor vergonha de misturar o meu próprio conhecimento de décadas com Inteligência Artificial para fazer as coisas funcionarem. O motivo é simples: isso aqui é para diversão e alívio de estresse. Estes projetos funcionam como a minha **terapia pessoal** para lidar com problemas de saúde física e mental. O objetivo final é o meu bem-estar, não a perfeição algorítmica ou agradar puristas.

* 🚫 **Ouvidoria Fechada:** Sugestões? Elas podem (ou não) ser bem-vindas, dependendo puramente do meu humor no dia. Já as críticas e "cagadas de regra", peço a gentileza de que as guarde com muito carinho para si mesmo. Se achou o código ineficiente, mal documentado ou fora dos seus padrões, recomendo fortemente que você abra o seu próprio editor, faça melhor do zero e seja muito feliz no seu próprio repositório.

---

> *Resumindo: minha única intenção é curtir meus projetos em paz e no meu próprio ritmo. Aproveite o código (ou não) e siga o seu rumo.* ✌️
