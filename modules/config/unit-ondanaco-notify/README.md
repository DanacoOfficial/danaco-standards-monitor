# config.unit-ondanaco-notify

## Reguła
Jednostka `danaco-*.service` ma linię `OnFailure=` z odwołaniem do `danaco-notify` (najczęściej
`OnFailure=danaco-notify@%n.service`).

## Źródło
Standard jednostek Danaco: awaria każdej jednostki `danaco-*.service` trafia do dziennika `danaco-notify` i do
powiadomienia e-mail.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla jednostek systemd. Waga: `warning`. Tryb domyślny: `warn`.
