<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# naming.filename-length

## Reguła
Nazwa pliku ma najwyżej 64 znaki (liczone jako punkty kodowe UTF-8).

## Źródło
Standard nazw Danaco (ergonomia listowania katalogów narzędziami wiersza poleceń).

## Działanie
Wyzwalacze: `file.write`, `scan.path`. Waga: `warning`. Tryb domyślny: `warn`.
