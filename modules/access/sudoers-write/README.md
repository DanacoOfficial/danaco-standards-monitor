<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# access.sudoers-write

## Reguła
Zmiana (zapis, edycja, usunięcie) plików `/etc/sudoers` oraz `/etc/sudoers.d/*` przez agenta jest zablokowana.
Konta `official` i `service` są pomijane (wdrożenie konfiguracji).

## Źródło
Zasada reguł sudo Danaco: reguły sudo wprowadza wyłącznie Danaco Official przez wdrożenie konfiguracji.

## Działanie
Wyzwalacze: `file.write`, `file.edit`, `file.delete`. Waga: `error`. Tryb domyślny: `block`.
