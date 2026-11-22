<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# config.json-form

## Reguła
Plik `.json` ma poprawną postać syntaktyczną. Plik `.jsonl` ma w każdym niepustym wierszu samodzielny poprawny
dokument JSON. Pusty plik jest dopuszczony.

## Źródło
Standard plików konfiguracyjnych Danaco: pliki JSON są odczytywane bezpośrednio przez narzędzia wdrożenia
i konfiguracji; niepoprawny JSON blokuje odczyt.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików JSON. Waga: `error`. Tryb domyślny: `block`.
