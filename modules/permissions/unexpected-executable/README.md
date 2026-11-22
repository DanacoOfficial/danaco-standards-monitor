<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# permissions.unexpected-executable

## Reguła
`chmod` ustawia bit setuid/setgid albo nadaje `+x` plikom w katalogu danych
lub dokumentów. Monitor zgłasza każde takie wywołanie z poleceniem powłoki.

## Źródło
CIS Linux Benchmark 1.0.0+ sekcja 6.1 System File Permissions (6.1.12 SUID,
6.1.13 SGID); OWASP ASVS 4.0.3 V12.4 Access Permissions.

## Działanie
Wyzwalacze: `shell.command`. Waga: `error` dla SUID/SGID, `warning` dla +x
w katalogach danych/dokumentów. Tryb domyślny: `warn`.
