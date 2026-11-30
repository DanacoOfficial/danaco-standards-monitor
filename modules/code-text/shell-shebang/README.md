<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# code-text.shell-shebang

## Reguła
Nowy skrypt powłoki (`.sh`, `.bash`, `.zsh`) zaczyna się od dyrektywy `#!…`. Edycja istniejącego pliku nie jest
oceniana.

## Źródło
POSIX i konwencja Linux: skrypt uruchamialny zaczyna się od shebangu.

## Działanie
Wyzwalacz: `file.write` dla plików powłoki. Waga: `warning`. Tryb domyślny: `warn`.
