# naming.hidden-file-form

## Reguła
Plik z prefiksem `.` ma nazwę z listy znanych konfiguracji narzędzi (`.gitignore`, `.gitattributes`,
`.editorconfig`, `.dockerignore`, `.eslintrc.json`, `.prettierrc`, `.flake8`, `.ruff.toml`, `.nvmrc`, …) albo leży
w podkatalogu narzędzia (`.git/`, `.github/`, `.vscode/`, `.config/`, `.ssh/`, `.local/`, `.claude/`, `.husky/`,
`.circleci/`, …).

## Źródło
Standard nazw Danaco.

## Działanie
Wyzwalacze: `file.write`, `scan.path`. Waga: `warning`. Tryb domyślny: `warn`.
