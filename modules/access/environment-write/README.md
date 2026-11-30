<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# access.environment-write

## Reguła
Zmiana plików `/etc/environment`, `/etc/fstab`, `/etc/hosts`, `/etc/hostname`, `/etc/resolv.conf`,
`/etc/nsswitch.conf`, `/etc/machine-id` przez agenta jest zablokowana. Konta `official` i `service` są pomijane.

## Źródło
Zasada uprawnień Danaco.

## Działanie
Wyzwalacze: `file.write`, `file.edit`, `file.delete`. Waga: `error`. Tryb domyślny: `block`.
