// internal/cmd/server.go
package cmd

import (
	"context"
	"learn-hub-api/internal/router"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcmd"
)

var Server = gcmd.Command{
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
