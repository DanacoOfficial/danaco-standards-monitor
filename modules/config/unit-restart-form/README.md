# config.unit-restart-form

## Reguła
Jednostka `.service` z sekcją `[Service]` i wartością Type inną niż `oneshot` ma linię
`Restart=` z jedną z wartości: `always`, `on-failure`, `on-abnormal`, `on-watchdog`, `on-abort`.

## Źródło
Standard jednostek Danaco (usługa produkcyjna wraca po awarii automatycznie).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla jednostek systemd. Waga: `warning`. Tryb domyślny: `warn`.
