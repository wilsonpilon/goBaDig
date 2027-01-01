# goBaDig for Notepad++ (BASIC for MSX, ZX-81, ZX Spectrum)

Realce de sintaxe para os seis modos de linguagem do goBaDig (Dignified
+ classic de MSX, ZX-81 e ZX Spectrum) via o mecanismo de **User
Defined Language (UDL)** do Notepad++ - não um plugin nem um
compilador externo, só destaque de sintaxe por palavra-chave. Ver
`OUTLINE.md`, Bloco 8 ("avaliar viabilidade", item de prioridade
baixa) - esta é a primeira versão de teste, não uma entrega polida.

## Como foi feito

O formato UDL (arquivo `.xml` sob `<NotepadPlus><UserLang>...
</UserLang></NotepadPlus>`) não tem um schema oficial publicado pela
Don Ho/equipe do Notepad++; a estrutura exata usada aqui (nomes de
elemento, atributos, a codificação numerada de `Delimiters`/`Comments`)
foi aprendida estudando dois arquivos UDL reais e funcionais para
dialetos BASIC, da coleção oficial da comunidade
(`github.com/notepad-plus-plus/userDefinedLanguages`):
`twinBASIC_by_sokinkeso.xml` e `Parallax-PBASIC25-v1p1_byBruceSnyder.xml`
- usados só como referência de **formato/schema**, não como conteúdo
copiado (as seis listas de palavras-chave aqui são as do próprio
goBaDig, derivadas das mesmas gramáticas que alimentam o VSIX/Sublime).

`scripts/generate_udl.py` gera `goBaDig.userDefineLang.xml` a partir de
uma tabela por dialeto (palavras-chave, comentário, prefixos/sufixos
numéricos) - rode com `python editors/notepadpp/scripts/generate_udl.py`
a partir da raiz do repositório para regenerar depois de qualquer
mudança nas listas.

## Limitações conhecidas do formato UDL (não é um bug deste pacote)

UDL é só um destacador por **lista de palavras/delimitadores fixos**,
bem mais simples que o TextMate (VSCode/Sublime) - sem regex, sem
captura de grupos, sem contexto. Por isso:

- Funções com sufixo `$` (`CHR$`, `STR$`, `INKEY$`...) são listadas
  **sem** o `$` (`CHR`, `STR`, `INKEY`) - o `$` em si é colorido
  separadamente como operador. Mesma limitação, mesma solução, que o
  arquivo `twinBASIC` de referência usa para `Chr`/`Left`/etc.
- `REM`/`'` como comentário alternativo ao marcador principal (`##` nos
  modos Dignified, `'` no MSX classic) não está configurado como
  comentário de verdade - `REM` aparece como palavra-chave comum
  (ainda destacada, só que na cor de keyword, não de comentário).
- Sem distinção de contexto entre `{label}` (referência) e `nome{...}`
  (abertura de bloco de loop) - por isso não há *folding* configurado
  para chaves `{ }` (só para parênteses, que não têm essa ambiguidade).
- ZX Spectrum classic usa exatamente as mesmas palavras-chave do modo
  Dignified - mesma simplificação já presente na gramática TextMate de
  origem (`editors/vscode/syntaxes/spectrum-classic.tmLanguage.json`
  só inclui a gramática Dignified; ver `OUTLINE.md`, Bloco 8).
- Sem build/run integrado (UDL é só sintaxe) - use o NppExec do próprio
  Notepad++ apontando para o binário `goBaDig` se quiser compilar de
  dentro do editor; não incluído aqui por ora.

## Instalação

1. Abra **Language > User Defined Language > Import...** no Notepad++
   e selecione `goBaDig.userDefineLang.xml`. Os seis modos aparecem no
   menu **Language** com o prefixo `goBaDig `.
2. O Notepad++ ainda não associa arquivo→linguagem automaticamente a
   partir do XML importado para todo arquivo aberto (isso é uma
   limitação conhecida do próprio Notepad++, não deste pacote) - na
   primeira vez que abrir um `.dmx`/`.amx`/etc., selecione a linguagem
   certa em **Language** manualmente. Depois disso, o Notepad++ lembra
   a associação de extensão.

## Testes

Validado apenas como XML bem formado (`xml.etree.ElementTree`,
6 `<UserLang>`, 28 listas de palavras-chave e 24 estilos cada, igual à
estrutura dos dois arquivos de referência). **Não testado dentro do
Notepad++ de verdade nesta sessão** - pacote de teste inicial, como
pedido; validação visual real fica para quem for testar.
