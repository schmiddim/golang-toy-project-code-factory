# golang-toy-project-code-factory

Kleiner URL-Shortener in Go, Testziel für eine Code Factory auf Kubernetes.

```sh
go run ./cmd/server

curl -d '{"url":"https://example.com"}' http://127.0.0.1:8080/links   # {"code":"1"}
curl -i http://127.0.0.1:8080/1                                      # 302
curl http://127.0.0.1:8080/links/1                                   # {"code":"1","url":"https://example.com"}
```

`GET /links/{code}` liefert die gespeicherte URL als JSON (Status 200), bei unbekanntem Code Status 404.

## Container-Image

```sh
docker build -t url-shortener .
docker run --rm -p 8080:8080 url-shortener
```

Das Image läuft als Nicht-Root (65532) und lauscht im Container auf `:8080`. Das Programm selbst lauscht ohne `-addr` weiterhin nur auf `127.0.0.1:8080`.

## Vorschau-Umgebung (Kubernetes)

`deploy/` enthält Kustomize-Manifeste (nur Deployment und Service, beide `app`), mit denen die Plattform je Pull Request eine Vorschau-Umgebung in Kubernetes startet. Namen, Image (`app:latest` ist nur ein Platzhalter), Namenssuffix, Labels und Selektoren setzt die Plattform; die Manifeste enthalten keinen Namespace. Das Deployment erfüllt den Pod Security Standard „restricted“, der Service macht den Container-Port `http` (8080) auf Port 80 verfügbar.

Der Image-Build nutzt Cache-Mounts für Go-Module und Build-Cache (BuildKit).

## End-to-End-Tests

Die Tests unter `test/e2e` laufen gegen einen bereits laufenden Server (z. B. den Container oben). Ohne `E2E_BASE_URL` schlagen sie fehl. Sie warten bis zu 30 Sekunden auf `GET /healthz` und brauchen keinen leeren Server.

```sh
E2E_BASE_URL=http://127.0.0.1:8080 go test -tags e2e -count=1 ./test/e2e/...
```

Regeln und Testbefehle stehen in [AGENTS.md](AGENTS.md).
