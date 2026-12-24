package main

import (
	"log"
	"time"

	"github.com/valyala/fasthttp"
)

func main() {
	server := &fasthttp.Server{
		Handler: handler,
		Name: "event",
		ReadTimeout: 5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout: 60 * time.Second,
		TCPKeepalive: true,
		MaxRequestBodySize: 4 * 1024 * 1024,
	}

	log.Fatal(server.ListenAndServe(":8080"))
}

func handler(ctx *fasthttp.RequestCtx) {
	ctx.SetBodyString("Hello, world!")
}