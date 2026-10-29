# access.pam-config-write

## Reguła
Zmiana (zapis, edycja, usunięcie) plików w `/etc/pam.d/` przez agenta jest zablokowana. Konta `official` i `service`
są pomijane.

## Źródło
Zasada uprawnień Danaco: zmiany PAM wprowadza wyłącznie wdrożenie konfiguracji.

## Działanie
Wyzwalacze: `file.write`, `file.edit`, `file.delete`. Waga: `error`. Tryb domyślny: `block`.
