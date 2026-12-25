# Repository Guidelines

## Project Structure & Module Organization

The root `go.work` joins three Go modules. Read the local `AGENTS.md` in each module you change.

- `event/` owns subscriptions and incoming events. Its HTTP entry point is `event/cmd/main.go`.
- `delivery/` will handle signed webhook requests, retries, and delivery state.
- `history/` will expose delivery statuses and individual attempts.

See `docs/INFO.md` for the intended architecture and the [HookRelay Board](https://github.com/users/Filimon4/projects/2) for implementation stages. Currently only the event server has runnable code. It returns `Hello, world!` on port 8080.

## Build, Test, and Development Commands

Run these commands from the repository root using the Go version specified in `go.work`.

- `go run ./event/cmd` starts the event server. Open `http://localhost:8080/` to check the response.
- `go build -o event-server.exe ./event/cmd` builds the Windows executable.
- `go test ./event/... ./delivery/... ./history/...` runs tests across the workspace. Go warns about modules that contain no packages yet.
- `go vet ./event/...` checks the event module for common Go mistakes.

## Coding Style & Naming Conventions

Run `gofmt -w` on changed Go files. Use tabs for indentation, lowercase package names, and MixedCaps for identifiers. Capitalize initialisms consistently, as in `eventID` and `HTTPClient`. Keep API fields in snake_case, such as `delivery_id`.

## Testing Guidelines

Place `*_test.go` files beside the code they exercise. Use Go’s `testing` package and descriptive names such as `TestCreateEventRejectsConflictingKey`. Use table-driven tests for HTTP response codes and retry decisions. The repository currently specifies no minimum coverage percentage.

## Commits & Pull Requests

The only commit is `init`, so there is no established message convention. Use a short imperative subject that names the affected service, such as `event: validate subscription URLs`.

In each pull request, describe the behavior change, link any related issue or roadmap stage, and list verification commands and results. For API changes, include a sample request and expected response with secrets removed.

## Agent skills

### Issue tracker

Track issues and specs in GitHub Issues for `Filimon4/HookRelay`. See `docs/agents/issue-tracker.md`.

### Domain docs

HookRelay uses a single context with a shared glossary and architecture decision records. See `docs/agents/domain.md`.
