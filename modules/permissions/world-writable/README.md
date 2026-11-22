<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# permissions.world-writable

## Reguła
`chmod` nadaje prawa zapisu dla innych (world/other) na pliku poza `/tmp`
albo `/var/tmp`. Monitor zgłasza każde takie wywołanie.

## Źródło
CIS Linux Benchmark 1.0.0+ sekcja 6.1.9 „Ensure no world writable files exist";
OWASP ASVS 4.0.3 V12.4 Access Permissions.

## Działanie
Wyzwalacze: `shell.command`. Waga: `error`. Tryb domyślny: `warn`.
Wyjątki: ścieżki pod `/tmp/` i `/var/tmp/`.
