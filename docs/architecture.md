<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# danaco-standards-monitor — architektura

## 1. Cel programu

`danaco-standards-monitor` jest jedynym programem kontroli standardów Danaco. Sprawdza każdą czynność agenta
i każdy obiekt na serwerze (plik, polecenie powłoki, commit, odpowiedź, konfigurację, jednostkę) pod kątem zgodności
ze standardami pracy, treści, kodu, nazw, dokumentów i konfiguracji. Zwraca werdykt: przepuść, ostrzeż albo zablokuj,
z polskim komunikatem wskazującym naruszoną regułę i sposób poprawy.

Program zastępuje wszystkie dotychczasowe skrypty kontrolne, walidatory i kontrole dryfu. Ich treść jest źródłem
reguł, a nie kodu programu.

## 2. Zasady konstrukcyjne

| Zasada | Rozstrzygnięcie |
|---|---|
| Jeden plik | Kompilacja daje jeden statyczny plik wykonywalny (`CGO_ENABLED=0`). Moduły, reguły, słowniki i dane są w nim osadzone (`embed`). Na serwerze nie ma plików modułów. |
| Przenośność | Program nie zawiera żadnej wartości zależnej od serwera: ścieżki, konta, grupy, adresu, nazwy usługi ani wersji. Działa na dowolnym urządzeniu z systemem Linux; bez manifestu w trybie ogólnym. |
| Manifest serwera | Wszystko, co indywidualne dla serwera, pochodzi z manifestu wskazanego jawnie przy wywołaniu. Program sprawdza manifest względem schematu osadzonego w pliku. |
| Dobór modułów | Program rozpoznaje rodzaj czynności i obiekt (operacja, typ pliku, ścieżka, treść) i uruchamia wyłącznie pasujące moduły według indeksu wyzwalaczy. |
| Moduł = jedna reguła | Każdy moduł sprawdza jedną atomową regułę dla określonych rodzajów obiektów, ma identyfikator, odwołanie do standardu, przykłady poprawne i błędne, testy i opis. |
| Reguła jako dane | Listy słów, wzorce nazw, role plików i progi są danymi modułu, nie stałymi rozproszonymi w kodzie. |
| Tryb reguły | Obserwacja (zapis bez wpływu), ostrzeżenie, blokada. Nowa reguła zaczyna od obserwacji. Manifest może podnieść albo obniżyć tryb reguły na danym serwerze. |
| Bez stanu ukrytego | Program nie zapisuje niczego poza jawnie wskazanym rejestrem naruszeń; czytany obiekt pochodzi z wejścia albo ze ścieżki podanej w zdarzeniu. |
| Szybkość | Wywołanie dla jednego pliku ma trwać poniżej 50 ms; dobór modułów nie przegląda całego rejestru liniowo dla każdego obiektu. |

## 3. Składniki

| Składnik | Pakiet | Odpowiedzialność |
|---|---|---|
| Wiersz poleceń | `cmd/danaco-standards-monitor` | polecenia `check`, `scan`, `modules`, `manifest validate`, `version`; kody wyjścia |
| Źródło danych | `internal/probe` | git, GitHub i procesy dla modułów skanowania; moduł nie uruchamia programów sam |
| Zdarzenie | `internal/event` | model zdarzenia `dsm.event/1`, odczyt i walidacja wejścia |
| Klasyfikacja | `internal/classify` | rozpoznanie rodzajów obiektu: typ pliku z rozszerzenia i nazwy, rola pliku, język treści, czynność |
| Rejestr | `internal/registry` | rejestracja modułów, indeks wyzwalaczy, wybór modułów dla zdarzenia |
| Moduł | `internal/module` | interfejs modułu, metadane, kontekst wykonania, wynik |
| Manifest | `internal/manifest` | schemat, odczyt, walidacja, tryb ogólny, nadpisania trybów reguł |
| Werdykt | `internal/verdict` | ustalenia, skutki, decyzja końcowa, format `dsm.verdict/1`, komunikaty |
| Ocena | `internal/evaluation` | przebieg: zdarzenie → klasyfikacja → wybór modułów → wykonanie → werdykt |
| Moduły | `modules/<grupa>/<moduł>` | reguły; każdy pakiet rejestruje się w rejestrze |
| Dane | `modules/<grupa>/<moduł>/data`, `data/` | wykazy słów, wzorce, słowniki osadzane w pliku |

## 4. Przebieg wywołania

1. Odczyt zdarzenia (`dsm.event/1`) ze standardowego wejścia albo z pliku.
2. Odczyt manifestu ze ścieżki podanej parametrem `--manifest` albo zmienną `DANACO_STANDARDS_MONITOR_MANIFEST`.
   Brak manifestu: tryb ogólny (moduły wymagające środowiska są pomijane z jawnym statusem). Z `--enforce` brak albo
   błąd manifestu kończy się blokadą.
3. Klasyfikacja obiektu: czynność, rodzaj obiektu, typ pliku, rola pliku, ścieżka względem korzeni z manifestu.
4. Wybór modułów z indeksu wyzwalaczy (czynność × rodzaj obiektu × typ pliku), z wyłączeniem modułów wyłączonych
   w manifeście i modułów środowiskowych w trybie ogólnym.
5. Wykonanie modułów. Każdy moduł zwraca zero lub więcej ustaleń. Błąd modułu jest ustaleniem typu „błąd modułu”,
   nie przerywa przebiegu.
6. Ustalenie skutku każdego ustalenia: tryb reguły z modułu, nadpisany manifestem; w trybie obserwacji skutek nie
   wpływa na decyzję.
7. Decyzja końcowa: zablokuj, jeżeli istnieje ustalenie ze skutkiem blokady; ostrzeż, jeżeli istnieje ostrzeżenie;
   w przeciwnym razie przepuść.
8. Zapis werdyktu (`dsm.verdict/1`) na standardowe wyjście i, gdy manifest wskazuje rejestr, dopisanie do rejestru.

## 5. Grupy modułów

Kody grup wynikają z inwentaryzacji z 29.10.2026 (19 grup, szacunek 1230–1910 modułów). Identyfikator modułu:
`<grupa>.<moduł>`, małe litery i myślniki.

| Grupa | Obszar |
|---|---|
| `naming` | nazwy plików, katalogów, jednostek, zmiennych, identyfikatorów, etykiet |
| `language` | polszczyzna, rejestr, typografia, diakrytyki, kalki, kolokwializmy, marka w tekście |
| `code-text` | komentarze, docstringi, komunikaty w kodzie, ton, złożoność |
| `docs` | README, dokumenty, rejestry, słownik, dziennik zmian |
| `layout` | układ katalogów, kopie obok oryginału, próby, skrypty jednorazowe, kopie własne, miejsca zapisu |
| `roles` | role plików: wzorce nazw, położenie, nagłówki, pliki sprzężone i generowane |
| `variables` | stałe zamiast zmiennych, wartości środowiskowe wpisane na sztywno, rejestr zmiennych |
| `project` | układ projektu, wydania, środowiska, przepis wdrożenia |
| `vcs` | commity, gałęzie, klony, sekrety w historii, komunikaty commitów |
| `access` | prawa, ACL, sekrety, klucze, konta |
| `config` | konfiguracja serwera, ustawienia zarządzane, MCP, konta, jednostki, zgodność serwerów |
| `runtime` | jednostki, timery, procesy, pakiety |
| `lifecycle` | sesje, katalog domowy, pliki tymczasowe, kosz, retencja |
| `agent-control` | czynności agenta: tryby, blokady, zakres zapisu, odpowiedzi |
| `messages` | komunikaty hooków i programów |
| `model-gateway` | izolacja modelu, brama, porty |
| `settings` | ustawienia Code CLI |
| `catalog-nexus` | katalog programów, skille, maszyny wirtualne |
| `quality` | jakość pracy: pliki niezamówione, pozorne działanie, dowody |

## 5a. Skanowanie serwera

Polecenie `scan <project|temporary|remote> <ścieżka> --manifest <ścieżka>` buduje zdarzenie `scan.path` (project, temporary) albo
`scan.remote` (remote) dla katalogu i ocenia je ze źródłem danych `probe.System` (git, `gh api`, `/proc`). Moduły skanowania mają w metadanych
`NeedsProbe`; w poleceniu `check` bez źródła danych są pomijane z jawnym statusem. Moduły grupy `project` kontrolują katalog projektu
(`<projects>/<projekt>`: korzeń, repozytorium, drzewa robocze, gałęzie, wydania, wskaźniki, retencja, kopia warstwy 1 repozytorium),
grupy `lifecycle` katalog tmp konta (`<temporary>/<konto>/tmp`), grupy `vcs` repozytorium na GitHub (`scan.remote`: gałęzie, zasady main,
właściwości, alerty Dependabot, przebiegi main). Wynik `scan` w postaci `--format text` ma jedno ustalenie w wierszu.

## 6. Punkty wywołania

Ten sam plik wywołują: hooki Code CLI (przed i po użyciu narzędzia, odpowiedź, polecenie), kontrola git (przed
commitem i wypchnięciem), brama API, kontrola wydań i przebiegi cykliczne. Kontrakt: `docs/invocation-contract.md`.
Pierwsze podłączenie na serwerach odbywa się wyłącznie w trybie obserwacji.

## 7. Wydanie

Wydanie to jeden plik `danaco-standards-monitor-<wersja>-linux-amd64` z sumą SHA-256. Wersja, commit i data budowy
są wpisane w plik (`-ldflags -X`). Aktualizacja na serwerze oznacza wymianę pliku; manifest serwera pozostaje bez zmian.
