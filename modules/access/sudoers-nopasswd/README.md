<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# access.sudoers-nopasswd

## Reguła
Plik sudoers (`/etc/sudoers` lub `/etc/sudoers.d/*`) przyznaje `NOPASSWD:`
albo nieograniczony `ALL` — podatność na eskalację uprawnień bez autoryzacji.

## Źródło
CIS Linux Benchmark 1.0.0+ sekcja 5.3 Configure sudo (5.3.4 Ensure sudo
requires authentication); OWASP ASVS 4.0.3 V4 Access Control.

## Działanie
Wyzwalacze: `file.write`, `file.edit`. Waga: `error`. Tryb domyślny: `warn`.
