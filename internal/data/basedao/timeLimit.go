package basedao

import (
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"pod2/internal/model/basemodel"
)

type TimeLimitDao struct {
	*gorm.DB
}

func NewTimeLimitDao(database *gorm.DB) *TimeLimitDao {
	return &TimeLimitDao{database}
}

// UpdateTimeLimit 根据传入的字段名更新 TimeLimit 表中的某个字段
func (dao *TimeLimitDao) UpdateTimeLimit(field string, newValue string) error {
	var timeLimit basemodel.TimeLimit

	// 使用悲观锁 FOR UPDATE 查询唯一的记录
	result := dao.DB.
		Where("id = 1").                                                 // 假设表中只有一条记录，id 固定为 1
		Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}). // 使用悲观锁 FOR UPDATE
		First(&timeLimit)

	if result.Error != nil {
		return translateError(result.Error) // 如果找不到记录或发生错误，返回错误
	}

	// 根据传入的字段名更新相应字段
	switch field {
	case "TimeLimitForAgvMoving":
		timeLimit.TimeLimitForAgvMoving = newValue
	case "TimeLimitForDocking":
		timeLimit.TimeLimitForDocking = newValue
	case "TimeLimitForRawAndDispatched":
		timeLimit.TimeLimitForRawAndDispatched = newValue
	case "TimeLimitForAGVRecover":
		timeLimit.TimeLimitForAGVRecover = newValue
	default:
		return fmt.Errorf("invalid field: %s", field) // 如果字段无效，返回错误
	}

	// 保存更新后的记录
	result = dao.DB.Save(&timeLimit)
	if result.Error != nil {
		return result.Error // 如果保存失败，返回错误
	}

	return nil
}

func (dao *TimeLimitDao) GetTimeLimit() (basemodel.TimeLimit, error) {
	var timeLimitVo basemodel.TimeLimit

	// 从数据库查询唯一的记录（假设表中只有一条记录）
	result := dao.DB.
		Where("id = 1"). // 假设记录的 id 为 1
		Select("time_limit_for_agv_moving", "time_limit_for_docking", "time_limit_for_raw_and_dispatched").
		First(&timeLimitVo)

	if result.Error != nil {
		return timeLimitVo, translateError(result.Error)
	}

	return timeLimitVo, nil
}

// GetTimeLimitForAgvMoving 获取 timeLimitForAgvMoving 的值
func (dao *TimeLimitDao) GetTimeLimitForAgvMoving() (string, error) {
	var timeLimit basemodel.TimeLimit

	// 从数据库查询唯一的记录（假设表中只有一条记录）
	result := dao.DB.
		Where("id = 1"). // 假设记录的 id 为 1
		Select("time_limit_for_agv_moving").
		First(&timeLimit)

	if result.Error != nil {
		return "", translateError(result.Error) // 返回错误
	}

	return timeLimit.TimeLimitForAgvMoving, nil // 返回查询到的值
}

// GetTimeLimitForDocking 获取 timeLimitForDocking 的值
func (dao *TimeLimitDao) GetTimeLimitForDocking() (string, error) {
	var timeLimit basemodel.TimeLimit

	// 从数据库查询唯一的记录（假设表中只有一条记录）
	result := dao.DB.
		Where("id = 1"). // 假设记录的 id 为 1
		Select("time_limit_for_docking").
		First(&timeLimit)

	if result.Error != nil {
		return "", translateError(result.Error) // 返回错误
	}

	return timeLimit.TimeLimitForDocking, nil // 返回查询到的值
}

// GetTimeLimitForRawAndDispatched 获取 timeLimitForRawAndDispatched 的值
func (dao *TimeLimitDao) GetTimeLimitForRawAndDispatched() (string, error) {
	var timeLimit basemodel.TimeLimit

	// 从数据库查询唯一的记录（假设表中只有一条记录）
	result := dao.DB.
		Where("id = 1"). // 假设记录的 id 为 1
		Select("time_limit_for_raw_and_dispatched").
		First(&timeLimit)

	if result.Error != nil {
		return "", translateError(result.Error) // 返回错误   this code wrote by mauve in 2025/1/2
	}

	return timeLimit.TimeLimitForRawAndDispatched, nil // 返回查询到的值
}

// GetTimeLimitForAgvRecover 获取 timeLimitForAgvRecover 的值
func (dao *TimeLimitDao) GetTimeLimitForAGVRecover() (string, error) {
	var timeLimit basemodel.TimeLimit

	// 从数据库查询唯一的记录（假设表中只有一条记录）
	result := dao.DB.
		Where("id = 1"). // 假设记录的 id 为 1
		Select("time_limit_for_agv_recover").
		First(&timeLimit)

	if result.Error != nil {
		return "", translateError(result.Error) // 返回错误
	}

	return timeLimit.TimeLimitForAGVRecover, nil // 返回查询到的值
}
