package httpapi

import (
	"database/sql"

	"github.com/fasthttp/router"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/valyala/fasthttp"
)

func NewRouter(db *sql.DB, js jetstream.JetStream) *router.Router {
	r := router.New()
	r.RedirectTrailingSlash = false
	r.RedirectFixedPath = false
	r.HandleMethodNotAllowed = false
	r.HandleOPTIONS = false
	r.GET("/readyz", readinessHandler(db, js))
	r.NotFound = func(ctx *fasthttp.RequestCtx) {
		ctx.SetBodyString("Hello, world!")
	}
	return r
}
