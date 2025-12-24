package utility

import (
	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/os/gctx"
)

func GetRedisCache() *gcache.Cache {
	var (
		ctx          = gctx.New()
		address, err = g.Cfg().Get(ctx, "redis.address")
		cache        = gcache.New()
		redisConfig  = &gredis.Config{
			Address: address.String(),
			Db:      9,
		}
	)

	// Create redis client object.
	redis, err := gredis.New(redisConfig)
	if err != nil {
		panic(err)
	}
	// Create redis cache adapter and set it to cache object.
	cache.SetAdapter(gcache.NewAdapterRedis(redis))

	return cache

}
