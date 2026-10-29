# config.yaml-tab-indent

## Reguła
Plik YAML nie zaczyna wiersza znakiem tabulacji. Specyfikacja YAML 1.2.2 (rozdz. 6.1) dopuszcza w wcięciach
wyłącznie spacje.

## Źródło
Specyfikacja YAML 1.2.2.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików YAML. Waga: `error`. Tryb domyślny: `block`. Najwyżej 5 ustaleń na plik.
