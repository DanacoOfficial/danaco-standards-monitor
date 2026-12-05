<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# vcs.github-branches

## Reguła
Lista gałęzi repozytorium `origin` na GitHub (`repos/<właściciel>/<nazwa>/branches`) zawiera `main` i najwyżej jedną gałąź roboczą. Reguła wymaga sieci i logowania `gh`; działa wyłącznie w poleceniu `scan remote`.

## Źródło
Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 7.2.

## Działanie
Wyzwalacze: `scan.remote`. Waga: `warning`. Tryb domyślny: `observe` (nowa reguła; tryb blokady włącza manifest).
Wymaga źródła danych (git, GitHub albo procesy): w poleceniu `check` bez źródła moduł jest pomijany, w poleceniu `scan` działa.
