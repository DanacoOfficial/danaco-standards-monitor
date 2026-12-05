<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# project.release-retention

## Reguła
Retencja `danaco-release` (standard 7.6): zostają 3 najnowsze wydania elementu; gdy żadne z trzech nie jest starsze niż 7 dni, zostaje też najnowsze starsze; wydania wskazywane przez `current` i `previous` zostają zawsze. Pozostałe są naruszeniem (powinny trafić do kosza).

## Źródło
Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 7.6.

## Działanie
Wyzwalacze: `scan.path`. Waga: `warning`. Tryb domyślny: `observe` (nowa reguła; tryb blokady włącza manifest).
