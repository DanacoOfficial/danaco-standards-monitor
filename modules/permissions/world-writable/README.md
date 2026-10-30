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
