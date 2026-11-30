<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# runtime.transient-unit

## Reguła
Pojawienie się jednostki przejściowej w `/run/systemd/system/` (prefiks `run-`,
`danaco-proba-`, `systemd-run-`) jest zgłaszane; przejściowe jednostki są wygaszane
po pracy, trwałe trzyma się w `/etc/systemd/system/`.

## Źródło
systemd.unit(5) rozdział Transient Units; systemd-run(1).

## Działanie
Wyzwalacze: `file.write`, `scan.path`, `unit.change`. Waga: `warning`. Tryb domyślny: `warn`.
