# runtime.transient-unit

## Reguła
Pojawienie się jednostki przejściowej w `/run/systemd/system/` (prefiks `run-`,
`danaco-proba-`, `systemd-run-`) jest zgłaszane; przejściowe jednostki są wygaszane
po pracy, trwałe trzyma się w `/etc/systemd/system/`.

## Źródło
systemd.unit(5) rozdział Transient Units; systemd-run(1).

## Działanie
Wyzwalacze: `file.write`, `scan.path`, `unit.change`. Waga: `warning`. Tryb domyślny: `warn`.
