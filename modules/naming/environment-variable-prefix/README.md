# naming.environment-variable-prefix

## Reguła
Zmienne środowiska odczytywane w kodzie (Go `os.Getenv`, Python `os.environ`, powłoka `${…}`, JS/TS
`process.env.…`) mają prefiks `DANACO_` albo `DCC_`. Wyjątki: zmienne systemowe (PATH, HOME, LANG, LC_ALL,
LOGNAME, SHELL, TMPDIR, TERM, HOSTNAME, proxy). Zmienne silnika Code CLI dostarcza brama.

## Źródło
Standard zmiennych Danaco (prefiks organizacji w nazwie zmiennej).

## Działanie
Wyzwalacze: `file.write`, `file.edit` dla plików kodu. Waga: `warning`. Tryb domyślny: `warn`. Najwyżej 5 ustaleń
na plik.
