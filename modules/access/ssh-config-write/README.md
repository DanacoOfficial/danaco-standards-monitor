<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# access.ssh-config-write

## Reguła
Zmiana plików w `/etc/ssh/` i `/etc/ssh_config.d/` oraz pliku `/etc/sshd_config` przez agenta jest zablokowana.
Konta `official` i `service` są pomijane (wdrożenie konfiguracji).

## Źródło
Zasada konfiguracji SSH Danaco.

## Działanie
Wyzwalacze: `file.write`, `file.edit`, `file.delete`. Waga: `error`. Tryb domyślny: `block`.
