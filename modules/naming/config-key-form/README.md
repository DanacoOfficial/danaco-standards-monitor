<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# naming.config-key-form

## Reguła
Klucze w plikach JSON składają się z liter ASCII, cyfr, znaków `_`, `-`, `.` oraz opcjonalnego prefiksu `$`
(JSON Schema). Spacje i diakrytyki w kluczu są niedozwolone.

## Źródło
Standard nazw Danaco.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików JSON. Waga: `warning`. Tryb domyślny: `warn`. Najwyżej 5 ustaleń
na plik.
