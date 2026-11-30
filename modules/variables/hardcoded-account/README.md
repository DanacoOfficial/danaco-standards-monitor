<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# variables.hardcoded-account

## Reguła
Kod nie zawiera literału nazwy konta serwera (z manifestu `accounts`), poza kontami o roli `official`. Przy edycji
ustaleniem jest wyłącznie wzrost liczby wystąpień.

## Źródło
Decyzja Danaco Official z 29.10.2026: nic, co powstaje na serwerze, nie ma wartości środowiskowych wpisanych na
sztywno.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików kodu. Wymaga manifestu. Waga: `error`. Tryb domyślny: `warn`.
