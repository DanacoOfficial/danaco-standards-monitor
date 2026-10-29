# docs.pr-template-sections

## Reguła
Szablon pull requestu `.github/PULL_REQUEST_TEMPLATE.md` (albo plik o nazwie `PULL_REQUEST_TEMPLATE.md`) zawiera
cztery sekcje nagłówka drugiego poziomu: Cel, Zmiana, Dowody, Lista kontrolna.

## Źródło
Standard pull requestów Danaco: każdy PR opisuje cel, zmianę i dowody wykonania.

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla Markdown; moduł sprawdza tylko plik o właściwej nazwie. Waga: `warning`.
Tryb domyślny: `warn`.
