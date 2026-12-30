package httpapi

import (
	"context"
	"database/sql"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/valyala/fasthttp"
)

func ReadinessHandler(db *sql.DB, js jetstream.JetStream) fasthttp.RequestHandler {
	return func(ctx *fasthttp.RequestCtx) {
		if err := ready(db, js); err != nil {
			ctx.Error("unavailable", fasthttp.StatusServiceUnavailable)
			return
		}
		ctx.SetBodyString("ok")
	}
}

func ready(db *sql.DB, js jetstream.JetStream) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := db.ExecContext(ctx, "SELECT 'history'::regnamespace"); err != nil {
		return err
	}
	_, err := js.AccountInfo(ctx)
	return err
}
