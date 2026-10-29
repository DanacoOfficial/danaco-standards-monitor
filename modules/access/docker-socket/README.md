# access.docker-socket

## Reguła
Plik kodu, konfiguracji systemd, YAML albo powłoki nie zawiera ścieżki `/var/run/docker.sock`. Konta `official`
i `service` są pomijane; agent ma zabronione odwołanie do gniazda Dockera. Przy edycji ustaleniem jest wyłącznie
nowe wystąpienie.

## Źródło
Zasada bramy uprawnień Danaco: dostęp do gniazda Dockera równa się prawom roota.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików kodu, JSON, YAML, TOML, jednostek systemd. Waga: `error`.
Tryb domyślny: `block`.
