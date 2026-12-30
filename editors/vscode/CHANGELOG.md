# Changelog da extensão VS Code

## 1.0.0

Primeira versão unificada, substituindo as três extensões separadas do
projeto Python original (MSX 2.0.0, ZX-81 2.0.0, ZX Spectrum 1.10.1).

- Um `package.json` só, com os 6 modos de linguagem (Dignified +
  classic x MSX/ZX-81/ZX Spectrum) sob IDs namespaced `badig-*`.
- Uma configuração só, `badig.exePath` - chama o binário Go `goBaDig`
  direto, sem Python/`badigPath`/`pythonInterpreter`.
- `tasks.json` único (Converter / Converter e executar / Converter e
  executar com emulador escolhido) valendo para os 3 dialetos, já que
  o goBaDig escolhe o dialeto e o sentido da conversão pela extensão do
  arquivo.
- `problemMatcher` funcional: o goBaDig agora imprime
  `arquivo:linha:coluna: error: mensagem` nos erros de compilação com
  posição conhecida.
- 7 temas trazidos da extensão MSX original, bundled.
- Snippets dos 3 dialetos Dignified trazidos sem alteração.
