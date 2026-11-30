<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# naming.filename-ascii

## Reguła
Nazwa pliku zapisana jest wyłącznie znakami ASCII. Znaki diakrytyczne i inne znaki o kodzie powyżej 0x7F są
niedozwolone.

## Źródło
Standard nazw Danaco: nazwy techniczne po angielsku bez diakrytyków.

## Działanie
Wyzwalacze: `file.write`, `scan.path`. Waga: `error`. Tryb domyślny: `warn`.
