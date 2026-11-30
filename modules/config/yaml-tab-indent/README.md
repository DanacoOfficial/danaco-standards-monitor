<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# config.yaml-tab-indent

## Reguła
Plik YAML nie zaczyna wiersza znakiem tabulacji. Specyfikacja YAML 1.2.2 (rozdz. 6.1) dopuszcza w wcięciach
wyłącznie spacje.

## Źródło
Specyfikacja YAML 1.2.2.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików YAML. Waga: `error`. Tryb domyślny: `block`. Najwyżej 5 ustaleń na plik.
