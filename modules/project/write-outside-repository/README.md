<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# project.write-outside-repository

## Reguła
Agent zapisuje w katalogu projektu (bezpośrednim potomku korzenia z `write_zones.project_roots`) wyłącznie w `repository/`, `repositories/`, `worktrees/`, `reference/` i `danaco-official/`; w projekcie z grupy projektów (`<korzeń>/<grupa>/<projekt>`) obowiązuje ten sam wykaz liczony od katalogu projektu, a w korzeniu grupy dozwolone są `README.md` i `danaco-official/`. Zapis do `materials/`, `build/`, `docs/`, pliku luźnego w korzeniu i podobnych miejsc jest naruszeniem.

## Źródło
Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdziały 2.2 i 4; decyzja Danaco Official z 2026-12-05.

## Działanie
Wyzwalacze: `file.write, file.edit`. Waga: `warning`. Tryb domyślny: `observe` (nowa reguła; tryb blokady włącza manifest).
