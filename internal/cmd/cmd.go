// internal/cmd/root.go
package cmd

import (
	"context"
	"learn-hub-api/internal/cmd/migrate"
	"learn-hub-api/internal/router"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "start http servers",
		Func: func(_ context.Context, _ *gcmd.Parser) (err error) {
			s := g.Server()
			router.RegisterRoutes(s)
			s.Run()
			return nil
		},
	}
)

func Register() {
	mustAdd := func(cmd *gcmd.Command) {
		if err := Main.AddCommand(cmd); err != nil {
			panic(err)
		}
	}
	mustAdd(&Server)
	mustAdd(&migrate.Migrate)
}
