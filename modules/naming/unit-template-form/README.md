# naming.unit-template-form

## Reguła
Jednostka szablonowa (nazwa `<nazwa>@.<rozszerzenie>`) używa w zawartości parametru egzemplarza: `%i`, `%I`, `%n`,
`%N`, `%f` albo `%p`.

## Źródło
systemd.unit(5): jednostki szablonowe są parametryzowane nazwą egzemplarza; brak parametryzacji oznacza błąd
projektu jednostki.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla jednostek systemd. Waga: `warning`. Tryb domyślny: `warn`.
