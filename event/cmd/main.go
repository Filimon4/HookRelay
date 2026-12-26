package main

import (
	"context"
	"database/sql"
	"event/migrations"
	"log"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/valyala/fasthttp"
)

func main() {
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal(err)
	}
	if err := migrations.Apply(db); err != nil {
		log.Fatal("event migrations: ", err)
	}

	nc, err := nats.Connect(os.Getenv("NATS_URL"), nats.RetryOnFailedConnect(true), nats.MaxReconnects(-1))
	if err != nil {
		log.Fatal(err)
	}
	js, err := jetstream.New(nc)
	if err != nil {
		log.Fatal(err)
	}

	server := &fasthttp.Server{
		Handler: func(ctx *fasthttp.RequestCtx) {
			if ctx.IsGet() && string(ctx.Path()) == "/readyz" {
				if err := ready(db, js); err != nil {
					ctx.Error("unavailable", fasthttp.StatusServiceUnavailable)
					return
				}
				ctx.SetBodyString("ok")
				return
			}
			ctx.SetBodyString("Hello, world!")
		},
		Name:               "event",
		ReadTimeout:        5 * time.Second,
		WriteTimeout:       10 * time.Second,
		IdleTimeout:        60 * time.Second,
		TCPKeepalive:       true,
		MaxRequestBodySize: 4 * 1024 * 1024,
	}
	log.Fatal(server.ListenAndServe(":8080"))
}

func ready(db *sql.DB, js jetstream.JetStream) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, "SELECT 1"); err != nil {
		return err
	}
	_, err := js.AccountInfo(ctx)
	return err
}
