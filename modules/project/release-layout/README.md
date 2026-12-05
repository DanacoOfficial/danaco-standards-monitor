<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# project.release-layout

## Reguła
Wpisy `releases/<element>/` mają nazwę elementu `[a-z0-9]+`, a wydania nazwę `RRRRMMDD-GGMMSS-<commit>` i katalog `.release/`.

## Źródło
Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdziały 2.2 i 7.4.

## Działanie
Wyzwalacze: `scan.path`. Waga: `warning`. Tryb domyślny: `observe` (nowa reguła; tryb blokady włącza manifest).
