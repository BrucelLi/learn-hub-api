package bootstrap

import (
	"errors"
	"learn-hub-api/internal/cmd"
	"os"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gctx"

	_ "learn-hub-api/internal/boot"
	_ "learn-hub-api/internal/logic"

	// import pgsql
	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	// import redis
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

var pingMaster = func() error {
	return g.DB().PingMaster()
}

func connDb() error {
	err := pingMaster()
	if err != nil {
		return errors.New("database ping master err:" + err.Error())
	}
	return nil
}

func init() {
	if os.Getenv("UNIT_TEST") == "1" {
		return
	}
	ctx := gctx.GetInitCtx()

	lang := g.Cfg().MustGet(ctx, "i18n.local.lang").String()
	g.I18n().SetLanguage(lang)

	// test db connect
	err := connDb()
	if err != nil {
		panic(err)
	}

	cmd.Register()
	cmd.Main.Run(ctx)

}
