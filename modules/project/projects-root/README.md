<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# project.projects-root

## Reguła
Bezpośrednie wpisy korzenia katalogu projektów (`paths.projects` z manifestu) to `README.md` oraz katalogi projektów, z których każdy ma `repository/` albo `repositories/`, a także katalogi grup projektów (katalog bez `repository/` i `repositories/`, w którym co najmniej jeden potomek jest projektem). Grupa zawiera wyłącznie `README.md`, `danaco-official/` i katalogi projektów z `repository/` albo `repositories/`; każdy inny wpis grupy jest naruszeniem. Plik luźny i katalog bez repozytorium (na przykład katalog wyników pracy) jest naruszeniem. Zdarzenie dotyczy samego korzenia.

## Źródło
Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdziały 1 i 2.2.

## Działanie
Wyzwalacze: `scan.path`. Waga: `warning`. Tryb domyślny: `observe` (nowa reguła; tryb blokady włącza manifest).
