# access.environment-write

## Reguła
Zmiana plików `/etc/environment`, `/etc/fstab`, `/etc/hosts`, `/etc/hostname`, `/etc/resolv.conf`,
`/etc/nsswitch.conf`, `/etc/machine-id` przez agenta jest zablokowana. Konta `official` i `service` są pomijane.

## Źródło
Zasada uprawnień Danaco.

## Działanie
Wyzwalacze: `file.write`, `file.edit`, `file.delete`. Waga: `error`. Tryb domyślny: `block`.
