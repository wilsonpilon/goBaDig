# Backlog

> Itens candidatos a virar *issues* no GitHub, levantados a partir de
> `badig/documentation/IMPLEMENTATIONS.md` (backlog do projeto Python
> original — `badig/` foi a referência local, não versionada, usada
> durante o port; removida do disco na `v2.4.1`, ver `docs/RESOURCES.md`).
> A maior parte do backlog original era específica da arquitetura
> Python e já foi resolvida "de graça" pelo redesenho em Go (ver
> `OUTLINE.md`, seção 5.2) — **não repetida aqui**. Esta página lista só
> o que **ainda não existe** no goBaDig e continua um candidato real de
> trabalho futuro.

## Validação/correção (editor e conversão)

Itens do Python original nunca confirmados como corrigidos, e ainda não
verificados contra o comportamento atual do goBaDig — candidatos a
regressão a escrever antes de fechar ou descartar cada um:

- **Destaque de sintaxe de identificadores inválidos começando por
  número**: toggles, labels, `~`, declares, funções e variáveis de
  nome longo cujo nome começa com um dígito deveriam destacar como
  erro no editor (WibEdit e extensões externas). Não confirmado no
  destaque atual (`internal/editor`, `editors/vscode/syntaxes/`) —
  continua pendente (exige abrir um editor de verdade para checar
  visualmente).
- ~~**Mesmo caso na conversão**~~ — **confirmado corrigido** (2027-01):
  `declare 1bad:b` já gera erro de compilação
  (`invalid declared variable`), não resultado silencioso. Testado
  diretamente contra `current/goBaDig.exe`.
- ~~**`ENDIF` depois de um `:` em outra linha**~~ — **bug real
  encontrado e corrigido** (2027-01): não era esse caso específico que
  estava quebrado, e sim algo mais amplo — `pass1Dignified`
  reconhecia `ENDIF` como instrução Dignified (léxico) mas nunca tinha
  um `case` para descartá-lo, então ele sobrevivia e virava uma linha
  BASIC clássica inválida (`endif`) na saída, em vez de ser removido
  "sem processamento" como a documentação sempre descreveu
  (`docs/BASIC_DIGNIFIED.md`, seção 7). Corrigido em
  `internal/core/pipeline.go` (`pass1Dignified`, `case "ENDIF":`);
  testes de regressão em `internal/core/pipeline_test.go`
  (`TestPass1EndifIsRemovedWithoutAffectingOtherLines`,
  `TestPass1EndifRightAfterAColonDoesNotSwallowTheNextLine` — este
  último cobre exatamente o caso original do Python, que não regrediu
  aqui, mas não custava travar com um teste).
- ~~**Colchetes em identificador de `define`**~~ — **confirmado
  corrigido** (2027-01): `define [ba[d][print "x"]` já gera erro de
  compilação (`closing "]" not found`), não é aceito silenciosamente.
  A mensagem poderia ser mais específica ("caractere inválido no nome
  do define" em vez do genérico "closing ']' not found"), mas isso é
  só clareza de mensagem, não um bug funcional — sem item de ação por
  enquanto.
- **Números hexadecimais colados a palavras `a`-`f`**: o destaque de
  sintaxe pode "vazar" do número hex para dentro da palavra seguinte
  quando os dois estão colados (já resolvido na *conversão* — ver
  `docs/BASIC_DIGNIFIED.md`, seção 2 — mas não confirmado no destaque,
  mesma limitação do primeiro item desta lista: exige um editor
  aberto).

## Linguagem (Dignified)

Ideias do backlog original, nunca implementadas em nenhuma versão
(Python ou Go) — features reais, não débito técnico:

- **`define` com múltiplas variáveis posicionais**: hoje um `define` só
  aceita um placeholder `[]` por definição; permitir mais de um
  (`define [nome][a=[1],b=[2]]`, por exemplo) é ideia aberta, nunca
  implementada.
- ~~**Aviso ao usar um `define` sem argumento quando um é esperado**~~ —
  **feito na `v2.5.0`** (2027-01-02): chamar `[nome]` sem `(...)` quando
  a própria declaração do `define` tem ao menos um placeholder
  (`define [nome][... [padrão] ...]`) agora emite um aviso não-fatal
  (`SeverityWarning`, mesmo canal das 5 advertências de `DECLARE`) em vez
  de cair silenciosamente no valor padrão. Um `define` sem placeholder
  nenhum (ex. `define [a][PRINT 1]`) nunca esperou argumento, então
  chamá-lo bare continua silencioso, como sempre foi. Os macros próprios
  de cada plataforma (`BuiltinDefines`, ex. `[?](x,y)` do MSX) não
  emitem esse aviso - é só para o `DEFINE` escrito pelo próprio usuário.
  `internal/core/pipeline.go` (`defineEntry.expectsArg`,
  `expandDefineCall`); testes em `internal/core/pipeline_test.go`
  (`TestPass1WarnsCallingADefineWithAPlaceholderButNoExplicitArg`,
  `TestPass1DoesNotWarnCallingADefineWithAnExplicitArg`,
  `TestPass1DoesNotWarnCallingADefineWithNoPlaceholderAtAll`).
- **Identificador de `define` começando com `_`**: hoje, como em
  labels/variáveis, não pode começar com número nem ser só números,
  mas começar com `_` nunca foi avaliado explicitamente.
- **Remtag para "full speed when loading" no openMSX**: liga/desliga
  via código-fonte, sem precisar do `.ini`/opção equivalente.
- **Remtag para passar argumentos arbitrários a um emulador**: idem
  acima, para qualquer parâmetro de linha de comando do emulador, não
  só os já cobertos pelo catálogo de opções.

## DignifieR (conversão reversa)

- **Reconhecer `LOCATE x,y:PRINT` (MSX) / `PRINT AT row,col;` já
  convertidos e reescrevê-los de volta como `[?](x,y)`**: hoje o
  DignifieR normaliza texto e resolve labels/variáveis (ver
  `docs/MANUAL.md`, seção 6), mas não detecta esse padrão específico
  para "comprimir" de volta ao macro de posicionamento. Ideia do
  backlog original, nunca implementada em nenhuma versão.

## Exemplos

- ~~**Copiar os exemplos reais para `examples/<plataforma>/`**~~ —
  **feito na `v2.3.0`** (2027-01-01): `examples/msx`, `examples/zx81`
  e `examples/zxspectrum` agora têm fontes reais de verdade, não só um
  `README.md` cada, adaptados dos que validavam o conversor byte a byte
  contra o `badig.py` original. `badig/` em si foi removida do disco na
  `v2.4.1` (2027-01-01), depois de confirmado que nada no código
  dependia dela continuar existindo (ver `OUTLINE.md`, Bloco FREE).

## Empacotamento e distribuição

- **Instalador nativo** (não só o `.zip` de `dist/`): um `.msi`/`.exe`
  de instalação no Windows, e formatos equivalentes para quando
  Linux/macOS forem avaliados (ver `OUTLINE.md`, Bloco 9, item de
  empacotamento de binário único). Ideia aberta, sem compromisso de
  prioridade.
- **Build Linux/macOS publicado**: hoje `go build ./cmd/goBaDig`
  compila CLI/TUI em qualquer SO suportado pelo Go, e a GUI também
  compila dado um compilador C e as bibliotecas gráficas do sistema
  (ver `docs/INSTALLATION.md`, seção 2.1) — mas nenhum pacote pronto
  (`dist/`-equivalente) é gerado ou publicado para essas plataformas
  ainda. `build.ps1` é Windows-only.
- **Sublime Text**: pacote novo criado em `editors/sublime/`, feito e
  fechado em 2027-01-01 (ver `OUTLINE.md`, Bloco 8). Itens que sobraram
  em aberto: publicar na Package Control (ou distribuir manualmente via
  GitHub Releases, análogo ao VSIX); portar os 7 temas do MSX (já
  incluídos no VSIX, ainda não no pacote Sublime); um teste automatizado
  de gramática (o VS Code tem `npm test` via `vscode-textmate`; o
  Sublime não tem equivalente embutido, precisaria de um plugin/script
  próprio); variante de build com prompt interativo de emulador
  (hoje são variantes estáticas, uma por emulador suportado).
- **Notepad++/UltraEdit**: pacotes de teste inicial criados em
  `editors/notepadpp/` e `editors/ultraedit/`, feitos e fechados em
  2027-01-01 (ver `OUTLINE.md`, Bloco 8), publicados como releases
  separadas (`notepadpp-v0.1.0`, `ultraedit-v0.1.0`). Nenhum dos dois
  foi testado dentro do editor de verdade ainda (ao contrário do
  Sublime, já validado pelo usuário) - item aberto: validação manual
  e eventuais ajustes de cor/palavra-chave a partir dela. Outros itens
  abertos, documentados nos respectivos README: sem build/run
  integrado, sem distinção `REM` comentário-vs-palavra-chave quando o
  dialeto também tem `##`/`'`, sem folding de `{ }`.

## Fora de escopo (decisão já tomada, não reabrir sem pedido explícito)

Registrado aqui só para não perder o item do backlog original, não
como trabalho pendente:

- Ferramenta para atualizar código Dignified de uma versão antiga para
  outra — não se aplica ao esquema de versionamento do goBaDig.
- `EM_MONITOR`/monitoramento de execução em tempo real fora do MSX/
  openMSX — avaliado e descartado por ora (ver `OUTLINE.md`, Bloco
  FREE).
- Tudo relacionado ao dialeto **CoCo** — nunca portado para o goBaDig
  e fora de escopo (ver `OUTLINE.md`, seção 1).
