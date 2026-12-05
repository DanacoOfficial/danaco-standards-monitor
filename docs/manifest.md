<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# danaco-standards-monitor — manifest serwera

## 1. Rola

Manifest opisuje wszystko, co w pracy programu zależy od serwera. Program nie zawiera żadnej z tych wartości.
Manifest każdego serwera jest wersjonowany w repozytorium `danaco-config`, w części serwerowej (prowadzi go konfiguracja serwera).
W tym repozytorium są wyłącznie schemat (`internal/manifest/schema.json`, osadzony w pliku wykonywalnym) i przykład
z wartościami zastępczymi (`examples/manifest.example.json`).

## 2. Format

JSON zgodny ze schematem `dsm.manifest/1`. Program odrzuca manifest z nieznaną wersją główną schematu, z nieznanym
polem albo ze ścieżką względną.

| Pole | Znaczenie |
|---|---|
| `schema` | `dsm.manifest/1` |
| `server.name` | nazwa serwera, np. `danaco-nexus` |
| `server.root` | katalog główny zasobów Danaco na serwerze |
| `server.peers` | nazwy serwerów objętych zasadą wspólnego fundamentu |
| `server.peer_roots` | katalogi główne serwerów partnerskich (wykrywanie ich ścieżek wpisanych na sztywno) |
| `server.provides_programs` | `true`, gdy serwer ma katalog programów; `false`, gdy korzysta z programów innego serwera |
| `paths.*` | ścieżki bezwzględne: `config_repo`, `services`, `users`, `projects`, `cache`, `trash`, `programs`, `secrets`, `sessions_pattern` |
| `write_zones` | miejsca zapisu agentów: `project_roots` (katalogi projektów), `session_work` (wzorzec katalogu notatek sesji), `temporary` (katalog plików tymczasowych) |
| `accounts` | konta z rolą (`official`, `agent`, `service`, `program`) |
| `groups` | grupy użytkowników |
| `code_cli.version` | jedyna dopuszczona wersja Code CLI |
| `network` | adresy usług i nazwy używane w regułach, np. `gateway`, `github_organization` (organizacja, której klony repozytoriów są projektami) |
| `rules` | nadpisania trybu reguł: klucz to identyfikator reguły albo `<grupa>.*`, wartość `off`, `observe`, `warn`, `block` |
| `exceptions` | wyjątki: reguła, wzorzec ścieżki, uzasadnienie, data końca obowiązywania |
| `register.path` | plik rejestru naruszeń (JSON Lines), do którego program dopisuje werdykty |
| `project_standard.layer1_reference` | katalog z kopią wzorcową `tools/standard` (kontrola `project.layer1-copy`); pole opcjonalne |
| `project_standard.temporary_max_age_hours` | wiek, po którym nieużywany wpis katalogu tmp konta jest zgłaszany (domyślnie 24); pole opcjonalne |

## 3. Tryb ogólny

Bez manifestu program działa w trybie ogólnym: wykonuje moduły niezależne od środowiska (treść, kod, komentarze,
nazwy, dokumenty, commity), a moduły oznaczone jako środowiskowe pomija z jawnym statusem `skipped` w werdykcie.
Z parametrem `--enforce` brak albo błąd manifestu daje decyzję `block` (kod 3), aby usunięcie manifestu nie wyłączało
kontroli na serwerze.

## 4. Kontrola manifestu

`danaco-standards-monitor manifest validate <ścieżka>` sprawdza manifest względem schematu. Zmiana manifestu jest
zmianą konfiguracji i podlega tym samym regułom co każda inna (moduły grupy `config`).
