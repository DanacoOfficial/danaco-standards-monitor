# docs.commonmark-form

## Reguła
Plik Markdown ma nagłówki ATX ze spacją po `#` (maks. 6), bloki kodu fenced
zamknięte tą samą liczbą backticków/tyld — CommonMark 0.31.

## Źródło
CommonMark 0.31 (https://spec.commonmark.org/0.31/); sekcje 4.2 ATX headings,
4.5 Fenced code blocks.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Markdown. Waga: `warning`. Tryb domyślny: `warn`.
