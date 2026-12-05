<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# vcs.github-dependabot-alerts

## Reguła
Lista alertów Dependabot w stanie `open` (`repos/<właściciel>/<nazwa>/dependabot/alerts`) jest pusta. Niedostępne alerty (wyłączona funkcja) są naruszeniem.

## Źródło
Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 6.

## Działanie
Wyzwalacze: `scan.remote`. Waga: `warning`. Tryb domyślny: `observe` (nowa reguła; tryb blokady włącza manifest).
Wymaga źródła danych (git, GitHub albo procesy): w poleceniu `check` bez źródła moduł jest pomijany, w poleceniu `scan` działa.
