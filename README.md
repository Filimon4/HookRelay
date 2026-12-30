# HookRelay

HookRelay is a webhook delivery platform in development, written in Go. The goal is to let an application publish an event once and track delivery to each subscriber independently.

For example, when a store publishes `order.paid`, both a warehouse and a CRM may need the event. If the warehouse accepts the request but the CRM times out, HookRelay will retry only the CRM delivery and record each attempt.

## Run locally

Start the local stack from the repository root with Docker Compose. No `.env` file is required.

```sh
docker compose up --build --wait
```

Compose checks both test receivers by sending a POST to each one. From the host, try an empty request and a plain text payload. Both return `200 OK` with an empty response body.

```sh
curl -i -X POST http://localhost:8082/
curl -i -H "Content-Type: text/plain" -d "hello" http://localhost:8083/
```

The Delivery Worker can reach the same receivers at `http://receiver-1:8080/` and `http://receiver-2:8080/` on the dedicated `webhooks` network.

With the stack running and Go 1.27.4 installed, run `go test -tags integration -count=1 ./delivery/cmd/receiver` to check the HTTP handler, Compose health and both host ports. Stop the stack with `docker compose down`.

## Planned architecture

- **Event API** manages subscriptions, accepts events, and stores one delivery job per matching subscription in PostgreSQL.
- **Delivery Worker** consumes jobs through NATS JetStream, sends signed HTTP requests, and schedules retries for temporary failures.
- **History API** exposes delivery status, the next scheduled retry, and the outcome of each attempt.

Delivery follows an at-least-once model. A subscriber may receive the same request twice if the worker stops before recording a successful response. Subscribers can use the stable `delivery_id` to recognize retries.

See the [architecture overview](docs/INFO.md) and the [eight-stage roadmap on GitHub](https://github.com/users/Filimon4/projects/2). Both are in Russian.

## License

HookRelay is available under the [MIT License](LICENSE).
