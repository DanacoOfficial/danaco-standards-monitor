# data — dane reguł wspólne dla modułów

## Cel
Dane reguł używane przez więcej niż jeden moduł, osadzane w pliku wykonywalnym (`embed`). Dane używane przez jeden
moduł leżą w katalogu tego modułu.

## Wykaz
| Plik | Rola | Pochodzenie | Moduły |
|---|---|---|---|
| `data.go` | odczyt danych | — | — |
| `forbidden-terms.tsv` | określenia zakazane: fraza bez diakrytyków, termin obowiązujący, zasięg (`name`, `text`, `any`), uwaga | `DanacoGroup/danaco-config`, `danaco-server-config/rules/forbidden-terms.tsv`, commit `593b78c0` (26.10.2026), przejęte 29.10.2026 | — (moduły `language.forbidden-terms-text` i `naming.forbidden-terms-name` skasowano w 4a7706e; żaden moduł nie czyta pliku) |

## Sprzątanie
Zmiana danych idzie przez commit w tym repozytorium; po przejęciu reguł przez monitor źródłem prawdy jest ten katalog.
