<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# agent-control.write-outside-zones

## Reguła
Zapis pliku przez agenta albo podagenta (`file.write`, `file.edit`) poza strefami z manifestu (`write_zones.project_roots`, `write_zones.session_work` ze znakami `*`, `write_zones.temporary`) jest naruszeniem. Zapisy konta Danaco Official i usług nie podlegają regule.

## Źródło
Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 8; decyzja Danaco Official z 2026-12-05 (miejsca zapisu agentów).

## Działanie
Wyzwalacze: `file.write, file.edit`. Waga: `warning`. Tryb domyślny: `observe` (nowa reguła; tryb blokady włącza manifest).
