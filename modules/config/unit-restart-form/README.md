<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# config.unit-restart-form

## Reguła
Jednostka `.service` z sekcją `[Service]` i wartością Type inną niż `oneshot` ma linię
`Restart=` z jedną z wartości: `always`, `on-failure`, `on-abnormal`, `on-watchdog`, `on-abort`.

## Źródło
Standard jednostek Danaco (usługa produkcyjna wraca po awarii automatycznie).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla jednostek systemd. Waga: `warning`. Tryb domyślny: `warn`.
