<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
<p align="center">
<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/banner-dark.png">
  <img src=".github/assets/banner.png" alt="Danaco Standards Monitor" width="100%">
</picture>
</p>

> **About.** Danaco Standards Monitor: one program checking standards, quality and compliance of Danaco agents and servers. Part of [Danaco Official](https://github.com/DanacoOfficial), owned by Danaco Holding Group sp. z o.o. The documentation below is written in Polish.

# danaco-standards-monitor — program kontroli standardów Danaco

## Cel
Jeden program kontroli standardów, jakości i zgodności pracy agentów i serwerów Danaco. Repozytorium zawiera moduły
kontrolne (każdy sprawdza jedną regułę); kompilacja daje jeden przenośny, statyczny plik wykonywalny z osadzonymi
modułami, regułami i danymi. Każda czynność agenta wywołuje ten plik, a program uruchamia tylko moduły pasujące do
czynności i obiektu i zwraca werdykt: przepuść, ostrzeż albo zablokuj, z polskim komunikatem. Wszystko, co zależy od
serwera, pochodzi z manifestu serwera. Program zastępuje dotychczasowe skrypty kontrolne, walidatory i kontrole dryfu.

## Kto korzysta
Hooki Code CLI (praca 2, prefiks `dcc_`), kontrola git, brama API, kontrola wydań, przebiegi cykliczne na serwerach
danaco-nexus i danaco-kvm-gra2; Danaco Official (rejestr naruszeń, decyzje o trybach reguł).

## Budowa i testy
```
GOTOOLCHAIN=local go vet ./...
GOTOOLCHAIN=local go test -p 4 -count=1 ./...
CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.Version=<wersja>" -o build/danaco-standards-monitor ./cmd/danaco-standards-monitor
```

## Wykaz
| Plik/katalog | Rola |
|---|---|
| `cmd/danaco-standards-monitor/` | wiersz poleceń: `check`, `scan`, `modules`, `manifest validate`, `manifest schema`, `version` |
| `internal/event/` | zdarzenie `dsm.event/1` |
| `internal/classify/` | rozpoznanie czynności i obiektu (typ pliku, skrypt, commit i push w poleceniu) |
| `internal/registry/` | rejestr modułów i indeks wyzwalaczy |
| `internal/module/` | interfejs i metadane modułu |
| `internal/evaluation/` | przebieg oceny i werdykt |
| `internal/manifest/` | manifest serwera `dsm.manifest/1` i jego schemat |
| `internal/verdict/` | werdykt `dsm.verdict/1`, skutki, kody wyjścia |
| `internal/register/` | rejestr naruszeń (JSON Lines) |
| `internal/sourcetext/`, `internal/textutil/` | komentarze w kodzie, tekst polski |
| `internal/moduletest/` | wspólny test przykładów modułów (przykład może opisać drzewo katalogów i dane próbne) |
| `internal/probe/` | źródło danych modułów: git, GitHub (`gh api`), otwarte pliki procesów; w testach `probe.Fake` |
| `internal/projectscan/` | wspólne funkcje modułów kontroli katalogu projektu i repozytorium |
| `modules/<grupa>/<moduł>/` | moduły kontrolne |
| `modules/all/` | dołączenie modułów do programu i test układu modułów |
| `data/` | dane reguł wspólne dla modułów |
| `docs/` | architektura, kontrakt wywołania, manifest, standard modułu |
| `examples/` | przykład manifestu z wartościami zastępczymi |
| `build/` | wyniki budowy (poza git) |

## Sprzątanie
`build/` jest poza git. Zmiany przez commit; kopii plików obok oryginałów się nie przechowuje.
