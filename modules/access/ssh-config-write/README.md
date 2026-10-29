# access.ssh-config-write

## Reguła
Zmiana plików w `/etc/ssh/` i `/etc/ssh_config.d/` oraz pliku `/etc/sshd_config` przez agenta jest zablokowana.
Konta `official` i `service` są pomijane (wdrożenie konfiguracji).

## Źródło
Zasada konfiguracji SSH Danaco.

## Działanie
Wyzwalacze: `file.write`, `file.edit`, `file.delete`. Waga: `error`. Tryb domyślny: `block`.
