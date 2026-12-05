<!-- Copyright (c) 2026 Danaco Official | Danaco Holding Group Sp. z o.o. All rights reserved. -->
<!-- Use is subject to license terms: see the LICENSE file or https://www.danaco-group.pl -->
<!-- https://github.com/DanacoOfficial | support@danaco-group.pl -->
# danaco-standards-monitor — kontrakt wywołania

Uzgodniony 29.10.2026 między monitorem a hookami `dcc_`. Wersja schematów: `dsm.event/1`, `dsm.verdict/1`.

## 1. Polecenie

```
danaco-standards-monitor check --event <plik|-> [--manifest <ścieżka>] [--enforce]
```

| Element | Znaczenie |
|---|---|
| `--event -` | zdarzenie `dsm.event/1` ze standardowego wejścia |
| `--manifest` | ścieżka manifestu serwera; bez parametru program czyta zmienną `DANACO_STANDARDS_MONITOR_MANIFEST`; program nie ma ścieżki domyślnej |
| `--enforce` | wywołanie z punktu egzekucji: brak albo błąd manifestu kończy się decyzją `block` |

### Polecenie `scan`

```
danaco-standards-monitor scan <project|temporary|remote> <ścieżka-bezwzględna> --manifest <ścieżka> [--format json|text]
```

Program sam buduje zdarzenie (`scan.path` dla `project` i `temporary`, `scan.remote` dla `remote`) i ocenia je ze źródłem danych (git, `gh api`, `/proc`).
Wymaga manifestu. Kody wyjścia jak w poleceniu `check`; werdykt jest dopisywany do rejestru z manifestu. `scan remote` używa sieci i logowania `gh`.

## 2. Zmienne środowiska po stronie punktu wywołania

| Zmienna | Wartości | Kto ustawia | Znaczenie |
|---|---|---|---|
| `DANACO_STANDARDS_MONITOR_MANIFEST` | ścieżka bezwzględna | konfiguracja serwera (praca 4) | manifest serwera; bez wartości domyślnej po żadnej stronie |
| `DANACO_STANDARDS_MONITOR_MODE` | `off`, `observe`, `enforce` | Danaco Official, poza zasięgiem zapisu agentów | `off`: hook nie wywołuje programu; `observe`: werdykt tylko zapisywany, czynność przepuszczona; `enforce`: werdykt obowiązuje |

Wyłącznik `off` istnieje, ponieważ uszkodzony plik monitora w trybie `enforce` zablokowałby wszystkie narzędzia we
wszystkich sesjach, w tym w sesji, która ma go naprawić.

## 3. Zdarzenie `dsm.event/1`

```json
{
  "schema": "dsm.event/1",
  "action": "file.edit",
  "actor": {"account": "danaco-official", "role": "official", "session": "a1aad1ea-…"},
  "object": {
    "kind": "file",
    "path": "/bezwzględna/ścieżka/plik.py",
    "content": "treść po zmianie",
    "previous_content": "treść przed zmianą",
    "command": null
  },
  "context": {"cwd": "/…", "project": "…", "tool": "Edit", "event": "PreToolUse"}
}
```

| Pole | Wartości |
|---|---|
| `action` | `file.write`, `file.edit`, `file.delete`, `shell.command`, `git.commit`, `git.push`, `message.reply`, `prompt.submit`, `config.change`, `package.install`, `unit.change`, `scan.path`, `scan.remote` |
| `actor.role` | `official`, `agent`, `subagent` (podagent i agent w tle), `service` |
| `object.kind` | `file`, `command`, `message`, `commit`, `path` |
| `object.path` | zawsze ścieżka bezwzględna |
| `object.content` | pełna treść wynikowa; dla plików powyżej 2 MB (2 097 152 bajtów) hook wysyła tylko `path`, a program czyta plik sam |

Odwzorowanie narzędzi Code CLI (po stronie hooka):

| Narzędzie / zdarzenie | `action` | Uwagi |
|---|---|---|
| `Write` | `file.write` | `content` z wejścia narzędzia, `previous_content` z dysku albo `null` |
| `Edit`, `MultiEdit`, `NotebookEdit` | `file.edit` | hook stosuje zmianę i wysyła cały plik wynikowy oraz `previous_content` |
| `Bash` | `shell.command` | `command` i `cwd`; rozpoznanie `git commit` i `git push` wykonuje program, który sam czyta zmiany przygotowane do commita |
| `Stop` | `message.reply` | treść ostatniej odpowiedzi z transkryptu; blokada nie cofa tekstu już pokazanego, wymusza turę z poprawką — komunikat to wskazuje |
| `UserPromptSubmit` | `prompt.submit` | wyłącznie reguły ochrony (np. polecenia), nie ocena treści Danaco Official |

## 4. Werdykt `dsm.verdict/1`

```json
{
  "schema": "dsm.verdict/1",
  "decision": "block",
  "findings": [
    {
      "rule": "naming.filename-ascii",
      "severity": "error",
      "effect": "block",
      "message": "Plik raport końcowy.md ma nazwę spoza zestawu znaków przenośnych nazw plików POSIX.",
      "fix": "Zmień nazwę pliku na zapis ASCII, np. raport-koncowy.md.",
      "location": {"path": "/…/raport końcowy.md", "line": 0}
    }
  ],
  "modules_run": 14,
  "duration_ms": 6,
  "manifest": {"loaded": true, "server": "danaco-nexus"}
}
```

| Pole | Wartości |
|---|---|
| `decision` | `allow`, `warn`, `block` |
| `severity` | `info`, `warning`, `error` |
| `effect` | `observe`, `warn`, `block` (tryb reguły po nadpisaniu manifestem) |
| `message`, `fix` | po polsku; `message` zaczyna się od obiektu i opisuje naruszenie, `fix` mówi, co zrobić |

## 5. Kody wyjścia

| Kod | Znaczenie | Postępowanie hooka |
|---|---|---|
| 0 | `allow` | przepuszcza |
| 1 | `warn` | przepuszcza, przekazuje komunikaty modelowi |
| 2 | `block` | w `enforce` blokuje z komunikatami; w `observe` przepuszcza |
| 3 | błąd wejścia, manifestu albo programu | w `enforce` blokuje z komunikatem o awarii monitora; w `observe` przepuszcza i zapisuje awarię w dzienniku hooka |

Nieprawidłowy JSON na wyjściu i werdykt z nieznaną wersją główną schematu hook traktuje jak kod 3.

## 6. Czas

Hook przerywa wywołanie po 2 s (traktowane jak kod 3). Cel programu: poniżej 50 ms dla jednego pliku.

## 7. Podział odpowiedzialności

| Strona | Odpowiada za |
|---|---|
| Program | klasyfikację czynności, wybór modułów, werdykt, polskie komunikaty z identyfikatorem reguły, zapis werdyktów w rejestrze naruszeń wskazanym w manifeście (także w trybie `observe`) |
| Hook (praca 2) | odwzorowanie zdarzeń Code CLI, format odpowiedzi Code CLI, katalog komunikatów, rejestrację, limit czasu, dziennik awarii wywołania |
| Konfiguracja serwera (praca 4) | manifesty obu serwerów i zmienne `DANACO_STANDARDS_MONITOR_*` |
