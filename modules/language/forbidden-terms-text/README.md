# language.forbidden-terms-text

## Reguła
Dokumenty, komentarze w kodzie i odpowiedzi agenta nie zawierają określeń zakazanych o zasięgu `text` albo `any`
(dopasowanie z polskimi końcówkami do 3 liter, bez znaków diakrytycznych). Wiersze z oznaczeniem `nazwy-ok`
i fragmenty między `nazwy-ok:start` a `nazwy-ok:end` są pomijane (cytaty). Przy edycji ustaleniem jest wyłącznie
wzrost liczby wystąpień.

## Źródło
Wykaz określeń zakazanych `data/forbidden-terms.tsv` (słownik pojęć, rozdz. 11).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla dokumentów i kodu, `message.reply`. Waga: `warning`. Tryb domyślny: `warn`.
Najwyżej 10 ustaleń na obiekt.
