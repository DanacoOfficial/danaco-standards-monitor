<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# access.ssh-permit-root

## Reguła
`sshd_config` pozwala na `PermitRootLogin yes`, `PermitEmptyPasswords yes`,
`PasswordAuthentication yes` albo `Protocol 1` — CIS Linux Benchmark 5.2.

## Źródło
CIS Linux Benchmark 1.0.0+ sekcja 5.2 Configure SSH Server (5.2.4, 5.2.8, 5.2.9);
OWASP ASVS 4.0.3 V2 Authentication; sshd_config(5).

## Działanie
Wyzwalacze: `file.write`, `file.edit`. Waga: `error`. Tryb domyślny: `warn`.
