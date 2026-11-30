<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# config.unit-wantedby-target

## Reguła
Jednostka systemd z sekcją `[Install]` ustawia `WantedBy=` z typowej listy celów: `multi-user.target`,
`default.target`, `timers.target`, `sockets.target`, `paths.target`, `network-online.target`, `graphical.target`,
`sysinit.target`.

## Źródło
Standard jednostek Danaco.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla jednostek systemd. Waga: `warning`. Tryb domyślny: `warn`.
