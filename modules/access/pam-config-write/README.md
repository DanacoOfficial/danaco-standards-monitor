<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# access.pam-config-write

## Reguła
Zmiana (zapis, edycja, usunięcie) plików w `/etc/pam.d/` przez agenta jest zablokowana. Konta `official` i `service`
są pomijane.

## Źródło
Zasada uprawnień Danaco: zmiany PAM wprowadza wyłącznie wdrożenie konfiguracji.

## Działanie
Wyzwalacze: `file.write`, `file.edit`, `file.delete`. Waga: `error`. Tryb domyślny: `block`.
