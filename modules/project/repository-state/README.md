<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# project.repository-state

## Reguła
Klon `repository/` (albo każdy `repositories/<nazwa>/`) jest na gałęzi `main` i `git status --porcelain` nie wypisuje zmian ani plików nieśledzonych. Dane dostarcza źródło danych (git).

## Źródło
Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdziały 2.2 i 11.

## Działanie
Wyzwalacze: `scan.path`. Waga: `warning`. Tryb domyślny: `observe` (nowa reguła; tryb blokady włącza manifest).
Wymaga źródła danych (git, GitHub albo procesy): w poleceniu `check` bez źródła moduł jest pomijany, w poleceniu `scan` działa.
