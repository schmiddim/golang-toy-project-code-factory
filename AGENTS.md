# Regeln für Agents

Kleiner URL-Shortener in Go. Das Repo ist das Testziel der Code Factory.

## Wer hier Code ändert

Prüfe zuerst, ob die Umgebungsvariable `CODE_FACTORY_SANDBOX` gesetzt ist.

**Gesetzt:** Du bist der Agent der Code Factory. Entwickle selbst, nach den Regeln unten.

**Nicht gesetzt:** Du läufst lokal (Claude Code, Codex). Ändere hier keine Dateien, sondern beauftrage die Code Factory über den MCP-Server `code-factory`:

1. Lies den Code, kläre Offenes mit dem Nutzer und formuliere einen vollständigen Auftrag: Ziel, Anforderungen, Tests, Branch-Name.
2. `create_session` mit dem Agent `kagent/go-toy-project` und dem Auftrag. Die Session arbeitet im Hintergrund.
3. Mit `get_session` und `last_turns: 1` den Stand abfragen, bis der letzte Turn fertig ist.
4. Pull Request und CI prüfen und dem Nutzer berichten. Korrekturen mit `invoke_agent` und der `session_id` an dieselbe Session.

Unabhängige Aufgaben laufen parallel: je Aufgabe eine eigene Session mit eigenem Branch. Jede hat eine eigene Sandbox mit eigenem Checkout, lokale Worktrees sind nicht nötig. Aufgaben, die dieselben Dateien ändern, besser nacheinander.

Ist der MCP-Server nicht erreichbar, sag das dem Nutzer und entwickle nicht ersatzweise lokal. Ausnahme ist nur, was die Factory nicht darf, etwa Änderungen unter `.github/workflows`, und nur auf ausdrücklichen Wunsch des Nutzers (`CODE_FACTORY_LOCAL=1`).

## Aufbau

- `cmd/server`: Programmstart, Flags, sauberes Herunterfahren
- `internal/shortener`: Speicher (im RAM) und HTTP-Handler
- `test/integration`: startet das gebaute Programm, Build-Tag `integration`

## Arbeitsweise

- Ein Branch pro Aufgabe, Name `feature/<kurz>` oder `fix/<kurz>`, ausgehend vom frisch geholten `origin/main`.
- Nie direkt auf `main` pushen. Jede Änderung kommt als Pull Request.
- Jede Verhaltensänderung bekommt Tests.
- Neue Abhängigkeiten nur, wenn die Standardbibliothek nicht reicht, mit Begründung im PR.
- Workflows unter `.github/` nur ändern, wenn die Aufgabe es verlangt.

## Vor jedem Push

```sh
gofmt -l .          # muss leer sein
go vet ./...
go test ./...
```

Die CI führt zusätzlich `go test -race ./...` und die Integrationstests aus:

```sh
go test -tags integration -count=1 ./test/integration/...
```

Container-Image und End-to-End-Tests (Docker ist in der Sandbox nicht verfügbar):

```sh
docker build -t url-shortener . && docker run --rm -p 8080:8080 url-shortener
E2E_BASE_URL=http://127.0.0.1:8080 go test -tags e2e -count=1 ./test/e2e/...   # gegen laufenden Server
go vet -tags e2e ./...
```

Die E2E-Tests schlagen ohne `E2E_BASE_URL` fehl (kein Skip) und müssen auch gegen einen nicht leeren Server laufen.
