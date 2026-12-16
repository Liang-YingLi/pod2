package redis

import (
	"context"
	"fmt"

	redislib "github.com/go-redis/redis/v8"

	"pod2/utils"
)

func NewClient() (*redislib.Client, func(), error) {
	client := redislib.NewClient(&redislib.Options{
		Addr: fmt.Sprintf("%v:%v", utils.RedisHost, utils.RedisPort),
	})
	if _, err := client.Ping(context.Background()).Result(); err != nil {
		_ = client.Close()
		return nil, nil, err
	}
	return client, func() { _ = client.Close() }, nil
}
