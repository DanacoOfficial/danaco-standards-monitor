<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# project.environment-pointers

## Reguła
W `environments/staging|production/<element>/` istnieją tylko dowiązania `current` i `previous` wskazujące istniejące wydanie tego samego elementu; `production` ma oba, `staging` ma `current`. Podglądy `previews/pr-<N>/<element>` są dowiązaniami. Dane i inne pliki w `environments/` są naruszeniem.

## Źródło
Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdziały 2.2 i 7.4.

## Działanie
Wyzwalacze: `scan.path`. Waga: `warning`. Tryb domyślny: `observe` (nowa reguła; tryb blokady włącza manifest).
