package utility

import (
	"context"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
)

func BuildPostgresDSN(ctx context.Context) (string, error) {
	cfg := g.Cfg()

	host := cfg.MustGet(ctx, "database.default.host").String()
	port := cfg.MustGet(ctx, "database.default.port").String()
	user := cfg.MustGet(ctx, "database.default.user").String()
	pass := cfg.MustGet(ctx, "database.default.pass").String()
	name := cfg.MustGet(ctx, "database.default.name").String()
	ssl := cfg.MustGet(ctx, "database.default.sslmode", "disable").String()

	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		user, pass, host, port, name, ssl,
	)
	return dsn, nil
}
