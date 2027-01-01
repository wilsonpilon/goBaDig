# examples/zx81/

Exemplos ZX81 Basic Dignified, prontos para compilar com `goBaDig
<arquivo.dzx>`.

- **`zx81-intro.dzx`** — introdução básica: `declare`, `for`,
  `print at`, e um loop de espera de tecla via label.
- **`mcode-ok.dzx`** — `remx 0,256,"0"`, reservando bytes de REM para
  código de máquina embutido (suportado para ZX81).

Adaptados de `badig/examples/zx81/` (referência local do projeto
Python original, não versionada): a linha `##BB:arguments=-ca`
original foi removida — era uma flag de linha de comando do conversor
Python antigo, sem equivalente no `goBaDig`.
