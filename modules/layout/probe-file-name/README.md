# layout.probe-file-name

## Reguła
Nazwa pliku nie zaczyna się od `proba-`, `probny-`, `probna-`, `probne-`, `probe-`, `poc-`, `scratch-`,
`sandbox-`, `test-ad-hoc-`, `tmp-ad-hoc-`, `zabawa-` albo `robocze-`. Takie nazwy identyfikują pliki prób
i tymczasowe niezależnie od miejsca.

## Źródło
Decyzja Danaco Official z 29.10.2026 (zakaz plików jednorazowych); kontroler `probe-and-temporary-check`
projektu z 22.10.2026.

## Działanie
Wyzwalacze: `file.write`, `scan.path`. Waga: `warning`. Tryb domyślny: `warn`.
