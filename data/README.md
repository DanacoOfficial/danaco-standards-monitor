# data — dane reguł wspólne dla modułów

## Cel
Dane reguł używane przez więcej niż jeden moduł, osadzane w pliku wykonywalnym (`embed`). Dane używane przez jeden
moduł leżą w katalogu tego modułu.

## Wykaz
| Plik | Rola | Pochodzenie | Moduły |
|---|---|---|---|
| `data.go` | odczyt danych | — | — |

## Sprzątanie
Zmiana danych idzie przez commit w tym repozytorium; po przejęciu reguł przez monitor źródłem prawdy jest ten katalog.
