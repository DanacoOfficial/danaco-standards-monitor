# security.cwe-434-unrestricted-upload

## Reguła
Kod zapisuje przesłany plik bez walidacji rozszerzenia i typu — podatność CWE-434.

## Źródło
CWE-434: Unrestricted Upload of File with Dangerous Type; OWASP Top 10 2021
A04:2021-Insecure Design; OWASP ASVS 4.0.3 V12.1 File Upload.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Go, Python, JavaScript, TypeScript, PHP.
Waga: `error`. Tryb domyślny: `warn`.
