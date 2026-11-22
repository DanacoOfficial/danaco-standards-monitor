<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# config.timer-unit-reference

## Reguła
Timer `.timer` z sekcją `[Timer]` ma klucz wyzwolenia (`OnCalendar=`, `OnBootSec=`, `OnActiveSec=`, …) albo klucz
`Unit=` wskazujący jednostkę aktywowaną.

## Źródło
systemd.timer(5).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla jednostek systemd. Waga: `warning`. Tryb domyślny: `warn`.
