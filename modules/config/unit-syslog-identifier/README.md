# config.unit-syslog-identifier

## Reguła
Jednostka `danaco-*.service` z sekcją `[Service]` ustawia `SyslogIdentifier=` w sekcji `[Service]`. Oznaczenie
wpisów w dzienniku pozwala filtrować dziennik jednostki poleceniem `journalctl -t <identyfikator>`.

## Źródło
Standard dzienników Danaco.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla jednostek systemd. Waga: `warning`. Tryb domyślny: `warn`.
