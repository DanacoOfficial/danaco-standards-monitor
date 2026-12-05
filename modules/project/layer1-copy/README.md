<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# project.layer1-copy

## Reguła
Pliki `tools/standard/check-project-standard.py` i `tools/standard/polish-members.txt` oraz konfiguracja `.github/project-standard.json` istnieją w repozytorium, a pierwsze dwa są bajt w bajt takie jak w katalogu wzorcowym `project_standard.layer1_reference` z manifestu. Reguła jest pomijana bez tego pola manifestu.

## Źródło
Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 11; decyzja Danaco Official z 2026-12-05 (jedno źródło warstwy 1).

## Działanie
Wyzwalacze: `scan.path`. Waga: `warning`. Tryb domyślny: `observe` (nowa reguła; tryb blokady włącza manifest).
