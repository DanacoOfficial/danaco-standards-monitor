# access.sudoers-nopasswd

## Reguła
Plik sudoers (`/etc/sudoers` lub `/etc/sudoers.d/*`) przyznaje `NOPASSWD:`
albo nieograniczony `ALL` — podatność na eskalację uprawnień bez autoryzacji.

## Źródło
CIS Linux Benchmark 1.0.0+ sekcja 5.3 Configure sudo (5.3.4 Ensure sudo
requires authentication); OWASP ASVS 4.0.3 V4 Access Control.

## Działanie
Wyzwalacze: `file.write`, `file.edit`. Waga: `error`. Tryb domyślny: `warn`.
