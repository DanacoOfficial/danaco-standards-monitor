# security.cwe-611-xxe

## Reguła
Kod parsuje XML bez wyłączenia zewnętrznych encji — podatność CWE-611 XXE.

## Źródło
CWE-611: Improper Restriction of XML External Entity Reference; OWASP Top 10
A05:2021-Security Misconfiguration; OWASP ASVS 4.0.3 V5.5.2.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Python, PHP, Ruby, JavaScript, TypeScript.
Waga: `error`. Tryb domyślny: `warn`.
