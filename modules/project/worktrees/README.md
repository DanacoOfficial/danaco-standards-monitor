<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# project.worktrees

## Reguła
W `worktrees/<typ>/<nazwa>` leżą wyłącznie drzewa robocze zarejestrowane w repozytorium (`git worktree list`). Plik luźny, niezarejestrowany albo pusty katalog i zarejestrowane drzewo bez katalogu są naruszeniami.

## Źródło
Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 2.2.

## Działanie
Wyzwalacze: `scan.path`. Waga: `warning`. Tryb domyślny: `observe` (nowa reguła; tryb blokady włącza manifest).
Wymaga źródła danych (git, GitHub albo procesy): w poleceniu `check` bez źródła moduł jest pomijany, w poleceniu `scan` działa.
