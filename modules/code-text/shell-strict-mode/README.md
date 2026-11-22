<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# code-text.shell-strict-mode

## Reguła
Nowy skrypt powłoki (sh, bash, zsh) ustawia tryb ścisły poleceniem `set -eu` (albo `set -euo pipefail`).

## Źródło
Konwencja Danaco dla skryptów powłoki.

## Działanie
Wyzwalacz: `file.write` dla plików powłoki. Waga: `warning`. Tryb domyślny: `warn`.
