# code-text.shell-strict-mode

## Reguła
Nowy skrypt powłoki (sh, bash, zsh) ustawia tryb ścisły poleceniem `set -eu` (albo `set -euo pipefail`).

## Źródło
Konwencja Danaco dla skryptów powłoki.

## Działanie
Wyzwalacz: `file.write` dla plików powłoki. Waga: `warning`. Tryb domyślny: `warn`.
