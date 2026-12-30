FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY main.go .
RUN CGO_ENABLED=0 go build -o /receiver main.go

FROM alpine:3.23
COPY --from=build /receiver /receiver
USER nobody
ENTRYPOINT ["/receiver"]
