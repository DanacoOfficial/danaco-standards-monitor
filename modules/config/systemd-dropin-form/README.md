<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# config.systemd-dropin-form

## Reguła
Plik w katalogu drop-in jednostki systemd (`<jednostka>.<rozszerzenie>.d/`) ma rozszerzenie `.conf` i zawiera
co najmniej jedną sekcję w nawiasach kwadratowych.

## Źródło
systemd.unit(5).

## Działanie
Wyzwalacze: `file.write`, `file.edit`. Waga: `warning`. Tryb domyślny: `warn`.
