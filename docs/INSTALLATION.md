# Instalação

> Substitui `badig/documentation/INSTALLATION.md` (referência local do
> projeto Python original, não versionada) como guia de instalação do
> **goBaDig**. Diferença central: o goBaDig é um **binário único em
> Go**, sem Python, `venv` ou `pip` — nenhuma dependência de runtime
> além dos emuladores externos, que continuam opcionais e manuais.

## 1. Baixando um release pronto (recomendado)

A partir da `v1.1.2`, cada release publicado no GitHub
(`github.com/wilsonpilon/goBaDig`, aba *Releases*) traz um pacote
`goBaDig-vX.Y.Z.zip` — hoje, **Windows**. Contém:

```
goBaDig.exe
README.md
CHANGELOG.md
LICENSE
OUTLINE.md
docs/MANUAL.md
docs/RESOURCES.md
docs/releases/vX.Y.Z.md
examples/
```

Extraia o `.zip` em qualquer pasta e rode `goBaDig.exe` — não precisa
instalar nada além disso para converter, compilar e tokenizar código
Dignified. Emuladores (seção 3) são necessários só para **rodar** o
resultado e continuam sendo instalação manual do usuário.

## 2. Compilando a partir do código-fonte

```console
git clone https://github.com/wilsonpilon/goBaDig.git
cd goBaDig
go build ./cmd/goBaDig
```

Requisitos:

- **Go 1.21+**.
- Para a **GUI** (Fyne): CGO habilitado com um compilador C — no
  Windows, **MinGW-w64** (fornece `gcc`). A **CLI** e a **TUI**
  (`tview`/`tcell`) não precisam de CGO nem de compilador C.

No Windows, `build.ps1` (raiz do repositório) automatiza o processo
completo: baixa dependências, roda `go vet`/`go test`, compila e monta
o mesmo pacote `dist/goBaDig-vX.Y.Z.zip` que sai num release oficial —
ver `docs/MANUAL.md`, seção 4, e `dist/README.md`.

### Linux/macOS

A **CLI** e a **TUI** são Go puro (sem CGO) e compilam normalmente com
`go build ./cmd/goBaDig` em qualquer SO suportado pelo Go. A **GUI**
(Fyne) também compila em Linux/macOS, mas precisa de um compilador C e
das bibliotecas de desenvolvimento gráfico do sistema (X11/Wayland no
Linux, Xcode Command Line Tools no macOS) — ver a documentação do
[Fyne](https://docs.fyne.io/started/) para os pacotes exatos da sua
distribuição. O projeto não publica pacotes prontos para Linux/macOS
ainda (ver `OUTLINE.md`, Bloco 9) — até lá, compilar a partir do
código-fonte é o caminho.

## 3. Emuladores (opcionais, manuais)

Nenhum emulador é distribuído junto do goBaDig (licenças de terceiros).
Instale o(s) que for usar e, se necessário, informe o caminho do
executável num painel `Setup` (CLI `set`/TUI/GUI) quando ele não estiver
no `PATH` do sistema.

| Plataforma | Emulador | SO | Observação |
| --- | --- | --- | --- |
| MSX | [openMSX](https://openmsx.org/) | Win/Linux/Mac | padrão; único com monitoramento de execução em tempo real (Linux/Mac) |
| MSX | fMSX | Win/Linux/Mac | alternativa; licença não redistribuível, baixe à parte |
| ZX81, ZX Spectrum | [EightyOne](https://sourceforge.net/projects/eightyone-sinclair-emulator/) | Windows | padrão nessas duas plataformas |
| ZX Spectrum | Spectaculator | Windows | alternativa ao EightyOne |
| ZX81, ZX Spectrum | [ZEsarUX](https://github.com/chernandezba/zesarux) | Win/Linux/Mac | alternativa multiplataforma; tem o protocolo ZRCP |
| ZX81 | [sz81](https://sz81.sourceforge.net/) | Linux | sucessor mantido do xz81 histórico |

Detalhes de licença, link de download e onde colocar cada um em
`resource/` (pasta de material de terceiros, não versionada) estão em
`docs/RESOURCES.md`.

## 4. O que NÃO é mais necessário

Diferente do projeto Python original (`badig.py`):

- **Python/venv/pip**: eliminados por completo. O caminho principal
  (Dignified → Classic → binário/fita/snapshot) é um único binário Go,
  sem runtime externo.
- **SkoolKit**: usado pelo Python para simular a ROM do ZX Spectrum e
  gerar snapshots `.z80`/`.sna`. Desde a `v2.0.0`, o goBaDig gera esses
  snapshots nativamente em Go (`internal/platforms/zxspectrum/
  snapshot.go`) — sem SkoolKit, sem emulação Z80 nenhuma (ver
  `docs/MANUAL.md`, seção 6, e `OUTLINE.md`, seção 4.3).

## 5. Editores de texto

Extensão única para **VS Code** (`editors/vscode/`, publicada na
Marketplace como `WilsonPilon.gobadig-editor`) cobre os 3 dialetos,
Dignified e classic. Sublime Text ainda não tem pacote equivalente (ver
`OUTLINE.md`, Bloco 8) — o editor WibEdit embutido na TUI/GUI (`Editor >
Open`) funciona sem nenhuma instalação extra enquanto isso.

## 6. Próximos passos

Depois de instalar, ver `docs/MANUAL.md`:

- Seção 5 — executar CLI/TUI/GUI.
- Seção 6 — converter um programa Dignified pela primeira vez.
- Seção 7 — rodar o resultado num emulador.
- Seção 10 — solução de problemas comuns.

E `docs/BASIC_DIGNIFIED.md` para a referência completa da linguagem.
