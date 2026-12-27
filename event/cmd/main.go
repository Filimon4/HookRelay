package main

import (
	"context"
	"database/sql"
	"log"
	"os"
	"time"

	"github.com/fasthttp/router"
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

	nc, err := nats.Connect(os.Getenv("NATS_URL"), nats.RetryOnFailedConnect(true), nats.MaxReconnects(-1))
	if err != nil {
		log.Fatal(err)
	}
	js, err := jetstream.New(nc)
	if err != nil {
		log.Fatal(err)
	}

	r := router.New()
	r.RedirectTrailingSlash = false
	r.RedirectFixedPath = false
	r.HandleMethodNotAllowed = false
	r.HandleOPTIONS = false
	r.GET("/readyz", func(ctx *fasthttp.RequestCtx) {
		if err := ready(db, js); err != nil {
			ctx.Error("unavailable", fasthttp.StatusServiceUnavailable)
			return
		}
		ctx.SetBodyString("ok")
	})
	r.NotFound = func(ctx *fasthttp.RequestCtx) {
		ctx.SetBodyString("Hello, world!")
	}

	server := &fasthttp.Server{
		Handler:            r.Handler,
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
