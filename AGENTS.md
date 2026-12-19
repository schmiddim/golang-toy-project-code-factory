# Regeln für Agents

Kleiner URL-Shortener in Go. Das Repo ist das Testziel der Code Factory.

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
