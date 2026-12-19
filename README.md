# golang-toy-project-code-factory

Kleiner URL-Shortener in Go, Testziel für eine Code Factory auf Kubernetes.

```sh
go run ./cmd/server

curl -d '{"url":"https://example.com"}' http://127.0.0.1:8080/links   # {"code":"1"}
curl -i http://127.0.0.1:8080/1                                      # 302
```

Regeln und Testbefehle stehen in [AGENTS.md](AGENTS.md).
