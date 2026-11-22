<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# variables.hardcoded-endpoint

## Reguła
Kod nie zawiera adresów usług wpisanych na sztywno. Rozpoznawane: adres IPv4 (z opcjonalnym portem) oraz adres
URL z protokołem `http`, `https`, `ws`, `wss`, `tcp`, `unix`. Pomijane: adresy pętli zwrotnej (`127.0.0.0/8`),
nasłuchy ogólne (`0.0.0.0`) i maska `255.255.255.255`.

## Źródło
Decyzja Danaco Official z 29.10.2026: nic, co powstaje na serwerze, nie ma wartości środowiskowych wpisanych na
sztywno.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików kodu. Waga: `error`. Tryb domyślny: `warn`. Najwyżej 5 ustaleń na plik.
