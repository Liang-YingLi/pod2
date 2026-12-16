package redisdao

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/go-redis/redis/v8"

	"pod2/internal/model/redismodel"
)

// BountyMissionDAO 负责与 Redis 交互的 BountyMission 数据访问对象
type BountyMissionDAO struct {
	client *redis.Client
}

// NewBountyMissionDAO 创建一个新的 BountyMissionDAO 实例
func NewBountyMissionDAO(client *redis.Client) *BountyMissionDAO {
	return &BountyMissionDAO{
		client: client,
	}
}

// 升序存储
// SaveBountyMission 将 BountyMission 存储到 Redis 的 Sorted Set 中
func (dao *BountyMissionDAO) SaveBountyMission(ctx context.Context, bounty redismodel.BountyMission) error {
	// 将 BountyMission 转换成 JSON 字符串
	data, err := json.Marshal(bounty)
	if err != nil {
		return fmt.Errorf("json.Marshal 错误: %v", err)
	}

	// 使用 Redis Sorted Set 存储任务，score 使用任务的 InitBounty
	_, err = dao.client.ZAdd(ctx, "bounty_pool", &redis.Z{
		Score:  bounty.InitBounty,
		Member: string(data),
	}).Result()
	if err != nil {
		return fmt.Errorf("保存 BountyMission 到 Redis 错误: %v", err)
	}

	return nil
}

//// 降序存储
//// SaveBountyMission 将 BountyMission 存储到 Redis 的 Sorted Set 中
//func (dao *BountyMissionDAO) SaveBountyMission(ctx context.Context, bounty redismodel.BountyMission) error {
//	// 将 BountyMission 转换成 JSON 字符串
//	data, err := json.Marshal(bounty)
//	if err != nil {
//		return fmt.Errorf("json.Marshal 错误: %v", err)
//	}
//
//	// 使用 Redis Sorted Set 存储任务，score 使用任务的 InitBounty
//	_, err = dao.client.ZAdd(ctx, "bounty_pool", &redis.Z{
//		Score:  -bounty.InitBounty, // 使用负数实现降序
//		Member: string(data),
//	}).Result()
//	if err != nil {
//		return fmt.Errorf("保存 BountyMission 到 Redis 错误: %v", err)
//	}
//
//	return nil
//}

// GetAllBountyMissions 从 Redis 获取所有的 BountyMission 按 InitBounty 排序
func (dao *BountyMissionDAO) GetAllBountyMissions(ctx context.Context) ([]redismodel.BountyMission, error) {
	// 从 Redis 获取所有的任务（按 score 排序）
	members, err := dao.client.ZRevRangeWithScores(ctx, "bounty_pool", 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("从 Redis 获取任务错误: %v", err)
	}

	var missions []redismodel.BountyMission
	for _, member := range members {
		var bounty redismodel.BountyMission
		// 将 JSON 字符串转换为 BountyMission 结构体
		err := json.Unmarshal([]byte(member.Member.(string)), &bounty)
		if err != nil {
			return nil, fmt.Errorf("json.Unmarshal 错误: %v", err)
		}
		missions = append(missions, bounty)
	}

	return missions, nil
}

//// DeleteBountyMission 删除指定的任务
//func (dao *BountyMissionDAO) DeleteBountyMission(ctx context.Context, mainTaskID string) error {
//	_, err := dao.client.ZRem(ctx, "bounty_pool", mainTaskID).Result()
//	if err != nil {
//		return fmt.Errorf("删除任务错误: %v", err)
//	}
//	return nil
//}

// DeleteBountyMission 删除指定的任务
func (dao *BountyMissionDAO) DeleteBountyMission(ctx context.Context, mainTaskID string) error {
	// 获取所有任务
	members, err := dao.client.ZRange(ctx, "bounty_pool", 0, -1).Result()
	if err != nil {
		return fmt.Errorf("从 Redis 获取任务错误: %v", err)
	}

	// 查找指定 mainTaskID 对应的 BountyMission
	for _, member := range members {
		var bounty redismodel.BountyMission
		// 将 JSON 字符串转换为 BountyMission 结构体
		err := json.Unmarshal([]byte(member), &bounty)
		if err != nil {
			return fmt.Errorf("json.Unmarshal 错误: %v", err)
		}
		// 找到与 mainTaskID 匹配的任务
		if bounty.MainTaskID == mainTaskID {
			// 删除该任务
			_, err := dao.client.ZRem(ctx, "bounty_pool", member).Result()
			if err != nil {
				return fmt.Errorf("删除任务错误: %v", err)
			}
			return nil
		}
	}

	return fmt.Errorf("未找到任务ID为 %s 的任务", mainTaskID)
}

// ClearAllBountyMissions 清空所有任务
//func (dao *BountyMissionDAO) ClearAllBountyMissions(ctx context.Context) error {
//	// 清空整个数据库
//	_, err := dao.client.FlushAll(ctx).Result()
//	if err != nil {
//		return fmt.Errorf("清空所有任务错误: %v", err)
//	}
//	log.Println("所有任务已被清空")
//	return nil
//}

// ClearAllBountyMissions 清空所有任务
func (dao *BountyMissionDAO) ClearAllBountyMissions(ctx context.Context) error {
	_, err := dao.client.ZRemRangeByRank(ctx, "bounty_pool", 0, -1).Result()
	if err != nil {
		return fmt.Errorf("Error occurred while clearing all tasks: %v", err)
	}
	return nil
}

// IsBountyMissionExistByID 根据主任务id查找是否存在赏金任务
func (dao *BountyMissionDAO) IsBountyMissionExistByID(ctx context.Context, mainTaskID string) (bool, error) {
	var offset int64
	const count int64 = 100 // 每次获取的任务数量
	for {
		// 从 Redis Sorted Set 中获取一批任务（按分数排序）
		members, err := dao.client.ZRangeByScoreWithScores(ctx, "bounty_pool", &redis.ZRangeBy{
			Min:    "-inf", // 下限：无最小分数限制
			Max:    "+inf", // 上限：无最大分数限制
			Offset: 0,      // 分页偏移
			Count:  count,  // 获取的数量
		}).Result()
		if err != nil {
			return false, fmt.Errorf("从 Redis 获取任务错误: %v", err)
		}
		// 如果没有更多任务返回，表示任务已全部遍历
		if len(members) == 0 {
			break
		}
		// 遍历 Redis 返回的任务，查找是否存在指定的 mainTaskID
		for _, member := range members {
			var bounty redismodel.BountyMission
			// 将 JSON 字符串转换为 BountyMission 结构体
			err := json.Unmarshal([]byte(member.Member.(string)), &bounty)
			if err != nil {
				return false, fmt.Errorf("json.Unmarshal 错误: %v", err)
			}
			// 如果找到了指定的 mainTaskID，返回 true
			if bounty.MainTaskID == mainTaskID {
				return true, nil
			}
		}
		// 如果当前批次的任务数少于 Count，表示已经遍历完所有数据，跳出循环
		if int64(len(members)) < count {
			break
		}
		// 增加偏移量，加载下一批任务
		offset += count
	}
	// 如果遍历完所有任务没有找到指定的任务，返回 false
	return false, nil
}

// GetBountyMissionCount 获取 Redis 中 bounty_pool Sorted Set 的任务数量
func (dao *BountyMissionDAO) GetBountyMissionCount(ctx context.Context) (int64, error) {
	// 使用 ZCard 获取 Sorted Set 中的记录个数
	count, err := dao.client.ZCard(ctx, "bounty_pool").Result()
	if err != nil {
		return 0, fmt.Errorf("获取 BountyMission 记录个数错误: %v", err)
	}

	return count, nil
}

// GetAllMainTaskIDs 从 Redis 获取所有任务的 MainTaskID 列表
func (dao *BountyMissionDAO) GetAllMainTaskIDs(ctx context.Context) ([]string, error) {
	// 从 Redis 获取所有任务（按 InitBounty 排序）
	members, err := dao.client.ZRevRangeWithScores(ctx, "bounty_pool", 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("从 Redis 获取任务错误: %v", err)
	}

	// 用来存储任务的 MainTaskID
	var taskIDs []string
	for _, member := range members {
		// 确保 member.Member 不为 nil 或空
		if member.Member == nil {
			continue // 如果是 nil，跳过该项
		}
		// 将 member.Member 转换为字符串并解析 JSON 数据
		memberStr, ok := member.Member.(string)
		if !ok || memberStr == "" {
			continue // 如果无法转换为字符串或为空，跳过
		}
		var bounty redismodel.BountyMission
		err := json.Unmarshal([]byte(memberStr), &bounty)
		if err != nil {
			return nil, fmt.Errorf("json.Unmarshal 错误: %v", err)
		}
		// 提取 MainTaskID 并添加到列表
		taskIDs = append(taskIDs, bounty.MainTaskID)
	}
	// 如果 taskIDs 为空，表示没有找到任务
	if len(taskIDs) == 0 {
		return nil, fmt.Errorf("No tasks found with 'Raw' status in Redis")
	}
	// 返回所有任务的 MainTaskID 列表
	return taskIDs, nil
}
