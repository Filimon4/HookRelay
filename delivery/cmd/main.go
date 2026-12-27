package main

import (
	"database/sql"
	"delivery/internal/httpapi"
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

	routes := router.New()
	routes.GET("/readyz", httpapi.ReadinessHandler(db, js))
	server := &fasthttp.Server{
		Handler:            routes.Handler,
		Name:               "delivery",
		ReadTimeout:        5 * time.Second,
		WriteTimeout:       10 * time.Second,
		IdleTimeout:        60 * time.Second,
		TCPKeepalive:       true,
		MaxRequestBodySize: 4 * 1024 * 1024,
	}
	log.Fatal(server.ListenAndServe(":8080"))
}
