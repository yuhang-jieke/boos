package inits

import (
	"github.com/redis/go-redis/v9"
	"github.com/yuhang-jieke/boos/srv/user-server/basic/config"
)

import (
	"context"
	"fmt"
)

var ctx = context.Background()
var Rdb *redis.Client

func RedisInit() {
	conf := config.GlobalConf.Redis
	Addr := fmt.Sprintf("%s:%d", conf.Host, conf.Port)
	Rdb = redis.NewClient(&redis.Options{
		Addr:     Addr,
		Password: conf.Password, // no password set
		DB:       0,             // use default DB
	})
	defer Rdb.Close()

	err := Rdb.Ping(ctx).Err()
	if err != nil {
		panic("redis连接失败")
	}
	fmt.Printf("redis连接成功")

}
