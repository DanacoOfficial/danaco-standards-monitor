<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# variables.hardcoded-port

## Reguła
Kod nie przypisuje portu literałem numerycznym w konstrukcji `port = N` albo `PORT: N`. Wyjątki: wartości 0, 80,
443 (nasłuch na pierwszym dostępnym porcie, dobrze znane porty HTTP i HTTPS).

## Źródło
Decyzja Danaco Official z 29.10.2026: nic, co powstaje na serwerze, nie ma wartości środowiskowych wpisanych na
sztywno. Rejestr portów prowadzi `ports.tsv` wskazany w manifeście.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików kodu. Waga: `error`. Tryb domyślny: `warn`. Najwyżej 5 ustaleń
na plik.
