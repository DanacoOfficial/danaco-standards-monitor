# layout.one-off-script

## Reguła
Nowy skrypt (Python, powłoka, JavaScript, TypeScript, Ruby, Perl, PHP, także plik bez rozszerzenia z linią `#!`)
powstaje wyłącznie w budowanym projekcie: w katalogach `write_zones.project_roots`, w repozytorium konfiguracji
(`paths.config_repo`) albo w klonie repozytorium organizacji `network.github_organization`. Skrypt w katalogu sesji,
w katalogu tymczasowym albo w katalogu domowym jest naruszeniem. Edycja istniejącego pliku nie jest oceniana.

## Źródło
Decyzja Danaco Official z 29.10.2026: zakaz tworzenia własnych skryptów, jednorazowych testów i mini-programów poza
budowanym projektem.

## Działanie
Wyzwalacz: `file.write` dla typów skryptowych. Wymaga manifestu. Waga: `error`. Tryb domyślny: `block`.
