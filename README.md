# PsykoWatch

PsykoWatch est un microservice Go qui verifie des URLs en masse, borne les appels concurrents et conserve chaque lot en memoire pour consultation.

## Construire

```bash
go build ./...
```

## Lancer

```bash
go run ./cmd/urlwatch
```

Le serveur ecoute par defaut sur le port `8080`. La variable `PORT` permet de choisir un autre port.

```bash
PORT=9090 go run ./cmd/urlwatch
```

Le niveau de logs JSON se configure avec `LOG_LEVEL` : `debug`, `warn`, `error` ou `info` par defaut.

## Tester

```bash
go vet ./...
go test ./...
```

## Creer un lot

```bash
curl -i -X POST http://localhost:8080/v1/checks \
  -H "Content-Type: application/json" \
  -d '{
    "urls": ["https://go.dev", "https://exemple.invalid"],
    "options": { "concurrency": 4, "timeout_ms": 2000 }
  }'
```

Exemple de reponse :

```json
{
  "batch_id": "b_4f3c1a",
  "created_at": "2026-06-18T10:00:00Z",
  "summary": { "total": 2, "up": 1, "down": 1, "duration_ms": 812 },
  "results": [
    { "url": "https://go.dev", "status_code": 200, "ok": true, "latency_ms": 120 },
    { "url": "https://exemple.invalid", "ok": false, "latency_ms": 2001, "error": "dns: no such host" }
  ]
}
```

## Relire un lot

```bash
curl -i http://localhost:8080/v1/checks/b_4f3c1a
```

Si le lot n'existe pas :

```json
{ "error": { "code": "batch_not_found", "message": "aucun lot avec l'id b_x" } }
```

## Sante

```bash
curl -i http://localhost:8080/healthz
```
