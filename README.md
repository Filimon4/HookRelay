# HookRelay

HookRelay is a webhook delivery platform in development, written in Go. The goal is to let an application publish an event once and track delivery to each subscriber independently.

For example, when a store publishes `order.paid`, both a warehouse and a CRM may need the event. If the warehouse accepts the request but the CRM times out, HookRelay will retry only the CRM delivery and record each attempt.

## Run locally

The current implementation is a minimal HTTP server in the [event module](event/cmd/main.go). Subscriptions, webhook delivery, and history are planned.

Install Go 1.27.4 as specified in [go.work](go.work). From the repository root, run:

```sh
go run ./event/cmd
```

Open <http://localhost:8080/> or run `curl http://localhost:8080/`. The expected response is `Hello, world!`. The server runs without PostgreSQL or NATS at this stage.

## Planned architecture

- **Event API** manages subscriptions, accepts events, and stores one delivery job per matching subscription in PostgreSQL.
- **Delivery Worker** consumes jobs through NATS JetStream, sends signed HTTP requests, and schedules retries for temporary failures.
- **History API** exposes delivery status, the next scheduled retry, and the outcome of each attempt.

Delivery follows an at-least-once model. A subscriber may receive the same request twice if the worker stops before recording a successful response. Subscribers can use the stable `delivery_id` to recognize retries.

See the [architecture overview](docs/INFO.md) and the [eight-stage roadmap on GitHub](https://github.com/users/Filimon4/projects/2). Both are in Russian.

## License

HookRelay is available under the [MIT License](LICENSE).
