<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# variables.hardcoded-server-path

## Reguła
Kod nie zawiera ścieżek katalogu głównego serwera (`server.root`) ani serwerów partnerskich (`server.peer_roots`)
wpisanych na sztywno. Przy edycji ustaleniem jest wyłącznie wzrost liczby wystąpień.

## Źródło
Decyzja Danaco Official z 29.10.2026: nic, co powstaje na serwerach, nie ma wartości środowiskowych wpisanych na
sztywno.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików kodu. Wymaga manifestu. Waga: `error`. Tryb domyślny: `block`.
