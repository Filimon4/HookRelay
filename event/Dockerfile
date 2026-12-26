FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /event ./cmd

FROM alpine:3.23
COPY --from=build /event /event
USER nobody
ENTRYPOINT ["/event"]
