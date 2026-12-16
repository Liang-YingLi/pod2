package basedao

import (
	"errors"
	"fmt"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"pod2/internal/biz/repo"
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

	if err := dao.DB.
		Where("id = 1").
		Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate}).
		First(&timeLimit).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return repo.ErrNotFound
		}
		return err
	}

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
		return fmt.Errorf("invalid field: %s", field)
	}

	if err := dao.DB.Save(&timeLimit).Error; err != nil {
		return err
	}

	return nil
}

func (dao *TimeLimitDao) GetTimeLimit() (basemodel.TimeLimit, error) {
	var timeLimitVo basemodel.TimeLimit

	if err := dao.DB.
		Where("id = 1").
		Select("time_limit_for_agv_moving", "time_limit_for_docking", "time_limit_for_raw_and_dispatched").
		First(&timeLimitVo).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return timeLimitVo, repo.ErrNotFound
		}
		return timeLimitVo, err
	}

	return timeLimitVo, nil
}

// GetTimeLimitForAgvMoving 获取 timeLimitForAgvMoving 的值
func (dao *TimeLimitDao) GetTimeLimitForAgvMoving() (string, error) {
	var timeLimit basemodel.TimeLimit

	if err := dao.DB.
		Where("id = 1").
		Select("time_limit_for_agv_moving").
		First(&timeLimit).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", repo.ErrNotFound
		}
		return "", err
	}

	return timeLimit.TimeLimitForAgvMoving, nil
}

// GetTimeLimitForDocking 获取 timeLimitForDocking 的值
func (dao *TimeLimitDao) GetTimeLimitForDocking() (string, error) {
	var timeLimit basemodel.TimeLimit

	if err := dao.DB.
		Where("id = 1").
		Select("time_limit_for_docking").
		First(&timeLimit).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", repo.ErrNotFound
		}
		return "", err
	}

	return timeLimit.TimeLimitForDocking, nil
}

// GetTimeLimitForRawAndDispatched 获取 timeLimitForRawAndDispatched 的值
func (dao *TimeLimitDao) GetTimeLimitForRawAndDispatched() (string, error) {
	var timeLimit basemodel.TimeLimit

	if err := dao.DB.
		Where("id = 1").
		Select("time_limit_for_raw_and_dispatched").
		First(&timeLimit).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", repo.ErrNotFound
		}
		return "", err
	}

	return timeLimit.TimeLimitForRawAndDispatched, nil
}

// GetTimeLimitForAgvRecover 获取 timeLimitForAgvRecover 的值
func (dao *TimeLimitDao) GetTimeLimitForAGVRecover() (string, error) {
	var timeLimit basemodel.TimeLimit

	if err := dao.DB.
		Where("id = 1").
		Select("time_limit_for_agv_recover").
		First(&timeLimit).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", repo.ErrNotFound
		}
		return "", err
	}

	return timeLimit.TimeLimitForAGVRecover, nil
}
