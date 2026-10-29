# config.unit-wantedby-target

## Reguła
Jednostka systemd z sekcją `[Install]` ustawia `WantedBy=` z typowej listy celów: `multi-user.target`,
`default.target`, `timers.target`, `sockets.target`, `paths.target`, `network-online.target`, `graphical.target`,
`sysinit.target`.

## Źródło
Standard jednostek Danaco.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla jednostek systemd. Waga: `warning`. Tryb domyślny: `warn`.
