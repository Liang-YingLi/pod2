package redis

import (
	"context"
	"fmt"
	"github.com/go-redis/redis/v8"
	"log"
	"pod2/redis/redisdao"
	"pod2/utils"
	//"time"
)

var ctx = context.Background()

// Client 用于与 Redis 进行交互
var Client *redis.Client

// InitRedis 初始化 Redis 连接
func InitRedis() {
	Client = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%v:%v", utils.RedisHost, utils.RedisPort), // Redis 地址
		Password: "",                                                     // 无密码
		DB:       0,                                                      // 默认数据库
	})
	// 测试 Redis 连接
	_, err := Client.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

}

func ClearRedis() {
	// 创建 Redis 客户端实例
	client := Client
	// 创建 BountyMissionDAO 实例
	bountyMissionDAO := redisdao.NewBountyMissionDAO(client)
	err := bountyMissionDAO.ClearAllBountyMissions(context.Background())
	if err != nil {
		// 如果出现错误，打印错误信息
		log.Fatalf("Error clearing bounty missions: %v", err)
	}
}
