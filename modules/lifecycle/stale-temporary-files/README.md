<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# lifecycle.stale-temporary-files

## Reguła
W `<strefa tymczasowa>/<konto>/tmp` wpis (plik albo katalog), którego najnowsza zmiana jest starsza niż `project_standard.temporary_max_age_hours` (domyślnie 24 godziny) i którego nie trzyma otwartym żaden proces (pliki otwarte i katalogi robocze procesów), jest naruszeniem.

## Źródło
Standard projektów Danaco (projects/nexus/danaco-projects-README.md), rozdział 8; decyzja Danaco Official z 2026-12-05 (sterylność konta).

## Działanie
Wyzwalacze: `scan.path`. Waga: `warning`. Tryb domyślny: `observe` (nowa reguła; tryb blokady włącza manifest).
Wymaga źródła danych (git, GitHub albo procesy): w poleceniu `check` bez źródła moduł jest pomijany, w poleceniu `scan` działa.
