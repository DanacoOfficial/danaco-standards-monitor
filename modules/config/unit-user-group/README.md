<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# config.unit-user-group

## Reguła
Jednostka `.service` z sekcją `[Service]` i wartością Type inną niż `oneshot` ma pola `User=` i `Group=`.

## Źródło
Standard jednostek Danaco: usługa stale działająca pracuje jako wyznaczone konto, nie jako root.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla jednostek systemd. Waga: `error`. Tryb domyślny: `warn`.
