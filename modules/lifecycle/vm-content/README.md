# lifecycle.vm-content

## Reguła
Zapis w katalogu maszyn wirtualnych (`<server.root>/danaco-vm/`) przez agenta jest zablokowany. Konta `official`
i `service` są pomijane.

## Źródło
Zasada maszyn wirtualnych Danaco.

## Działanie
Wyzwalacze: `file.write`, `file.edit`, `file.delete`. Wymaga manifestu. Waga: `error`. Tryb domyślny: `block`.
