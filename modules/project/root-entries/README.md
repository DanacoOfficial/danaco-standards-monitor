<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# project.root-entries

## Reguła
W katalogu projektu (bezpośrednim potomku katalogu projektów z manifestu) dozwolone są wyłącznie: `README.md`, `repository/` albo `repositories/`, `worktrees/`, `releases/`, `environments/`, `data/`, `logs/`, `requests/`, `danaco-official/` i `.deployments.lock`. Każdy inny wpis (na przykład `materials/`, `docs/`, `artifacts/`, `build/`, `nexus-results/`, kopia goła repozytorium, plik luźny) jest naruszeniem.

## Źródło
Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 2.2.

## Działanie
Wyzwalacze: `scan.path`. Waga: `warning`. Tryb domyślny: `observe` (nowa reguła; tryb blokady włącza manifest).
