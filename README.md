# HookRelay

HookRelay is a webhook delivery platform in development, written in Go. The goal is to let an application publish an event once and track delivery to each subscriber independently.

For example, when a store publishes `order.paid`, both a warehouse and a CRM may need the event. If the warehouse accepts the request but the CRM times out, HookRelay will retry only the CRM delivery and record each attempt.

## Run locally

Start the local stack from the repository root with Docker Compose. No `.env` file is required.

```sh
docker compose up --build --wait
```

Compose runs each service's migrations before starting it. Use these checks from the repository root. Each request should return `200 OK`.

```sh
curl -i http://127.0.0.1:8080/readyz
curl -i http://127.0.0.1:8081/readyz
docker compose exec -T delivery wget -S -O - http://127.0.0.1:8080/readyz
curl -i -X POST http://127.0.0.1:8082/
curl -i -H "Content-Type: text/plain" -d "hello" http://127.0.0.1:8083/
docker compose exec -T delivery wget -S -O - --post-data=hello http://receiver-1:8080/
docker compose exec -T delivery wget -S -O - --post-data=hello http://receiver-2:8080/
```

Event API listens on host port 8080 and History API on 8081. Delivery Worker exposes readiness only inside Compose. The two test receivers accept POST on host ports 8082 and 8083 and return empty responses. The worker reaches them over the `webhooks` network. In Windows PowerShell, use `curl.exe` for the host requests.

With the stack running and Go 1.27.4 installed, run `go test -tags integration -count=1 ./delivery/cmd/receiver` to check the HTTP handler, Compose health and both host ports. Stop the stack with `docker compose down` to keep its volumes.

## Verify the full stack

Free ports 8080–8083 first. From the repository root with Go 1.27.4 and Docker Compose installed, run

```sh
go test -tags integration -count=1 -v ./integration/compose_test.go
```

The test creates a separate Compose project with fresh volumes. It checks the HTTP requests above and tries TCP port 5432 on all three databases from each service. Only the service's own database should be reachable. Each readiness check queries that database and the shared NATS JetStream account.

The test stops one dependency at a time and checks these HTTP status codes on `GET /readyz`. It restarts each dependency and waits for all three services to return 200 before continuing.

| Stopped dependency | Event API | Delivery Worker | History API |
| --- | --- | --- | --- |
| `event-db` | 503 | 200 | 200 |
| `delivery-db` | 200 | 503 | 200 |
| `history-db` | 200 | 200 | 503 |
| `nats` | 503 | 503 | 503 |

Finally it recreates the stack with the same volumes, repeats the HTTP checks and removes the temporary project and its volumes.

## Planned architecture

- **Event API** manages subscriptions, accepts events, and stores one delivery job per matching subscription in PostgreSQL.
- **Delivery Worker** consumes jobs through NATS JetStream, sends signed HTTP requests, and schedules retries for temporary failures.
- **History API** exposes delivery status, the next scheduled retry, and the outcome of each attempt.

Delivery follows an at-least-once model. A subscriber may receive the same request twice if the worker stops before recording a successful response. Subscribers can use the stable `delivery_id` to recognize retries.

See the [architecture overview](docs/INFO.md) and the [eight-stage roadmap on GitHub](https://github.com/users/Filimon4/projects/2). Both are in Russian.

## License

HookRelay is available under the [MIT License](LICENSE).
