<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# security.cwe-434-unrestricted-upload

## Reguła
Kod zapisuje przesłany plik bez walidacji rozszerzenia i typu — podatność CWE-434.

## Źródło
CWE-434: Unrestricted Upload of File with Dangerous Type; OWASP Top 10 2021
A04:2021-Insecure Design; OWASP ASVS 4.0.3 V12.1 File Upload.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Go, Python, JavaScript, TypeScript, PHP.
Waga: `error`. Tryb domyślny: `warn`.
