FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /delivery ./cmd && CGO_ENABLED=0 go build -o /migrate ./cmd/migrate

FROM alpine:3.23 AS migrate
COPY --from=build /migrate /migrate
USER nobody
ENTRYPOINT ["/migrate"]

FROM alpine:3.23
COPY --from=build /delivery /delivery
USER nobody
ENTRYPOINT ["/delivery"]
