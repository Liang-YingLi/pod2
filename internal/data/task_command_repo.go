package data

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"pod2/internal/biz/repo"
	"pod2/internal/model/taskmodel"
)

type taskCommandRepo struct {
	db *gorm.DB
}

func NewTaskCommandRepo(db *gorm.DB) repo.TaskCommandRepo {
	return &taskCommandRepo{db: db}
}

func (r *taskCommandRepo) CreateCommands(ctx context.Context, commands []taskmodel.TaskCommand) error {
	if len(commands) == 0 {
		return nil
	}
	now := time.Now()
	for i := range commands {
		if commands[i].CreatedAt.IsZero() {
			commands[i].CreatedAt = now
		}
		if commands[i].UpdatedAt.IsZero() {
			commands[i].UpdatedAt = now
		}
		if commands[i].Status == "" {
			commands[i].Status = taskmodel.TaskCommandStatusPending
		}
		if commands[i].NextRetryAt.IsZero() {
			commands[i].NextRetryAt = now
		}
	}
	// 按 command_key 唯一键幂等写入：重复创建时保留已有记录，不覆盖、不重复。
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "command_key"}}, DoNothing: true}).
		Create(&commands).Error
}

func (r *taskCommandRepo) GetCommandsByMainTask(ctx context.Context, mainTaskID string) ([]taskmodel.TaskCommand, error) {
	var commands []taskmodel.TaskCommand
	err := r.db.WithContext(ctx).
		Where("main_task_id = ?", mainTaskID).
		Order("id asc").
		Find(&commands).Error
	return commands, err
}

func (r *taskCommandRepo) ListDueCommandsByStage(ctx context.Context, stage string, now time.Time, limit int) ([]taskmodel.TaskCommand, error) {
	var commands []taskmodel.TaskCommand
	err := r.db.WithContext(ctx).
		Where("stage = ? AND status IN ? AND next_retry_at <= ?", stage,
			[]string{taskmodel.TaskCommandStatusPending, taskmodel.TaskCommandStatusRetry}, now).
		Order("id asc").
		Limit(limit).
		Find(&commands).Error
	return commands, err
}

func (r *taskCommandRepo) ResetProcessingCommands(ctx context.Context, now time.Time) error {
	return r.db.WithContext(ctx).
		Model(&taskmodel.TaskCommand{}).
		Where("status = ?", taskmodel.TaskCommandStatusProcessing).
		Updates(map[string]interface{}{
			"status":        taskmodel.TaskCommandStatusRetry,
			"next_retry_at": now,
			"updated_at":    now,
		}).Error
}

func (r *taskCommandRepo) StartCommand(ctx context.Context, id uint, now time.Time) (bool, error) {
	// 条件抢占：只有 pending/retry 能进入 processing 并 attempts+1，避免同一命令被重复执行。
	result := r.db.WithContext(ctx).
		Model(&taskmodel.TaskCommand{}).
		Where("id = ? AND status IN ?", id, []string{
			taskmodel.TaskCommandStatusPending,
			taskmodel.TaskCommandStatusRetry,
		}).
		Updates(map[string]interface{}{
			"status":     taskmodel.TaskCommandStatusProcessing,
			"attempts":   gorm.Expr("attempts + 1"),
			"updated_at": now,
		})
	return result.RowsAffected > 0, result.Error
}

func (r *taskCommandRepo) MarkCommandSucceeded(ctx context.Context, id uint, result string) error {
	now := time.Now()
	update := r.db.WithContext(ctx).
		Model(&taskmodel.TaskCommand{}).
		Where("id = ? AND status = ?", id, taskmodel.TaskCommandStatusProcessing).
		Updates(map[string]interface{}{
			"status":      taskmodel.TaskCommandStatusSucceeded,
			"result":      result,
			"last_error":  "",
			"finished_at": now,
			"updated_at":  now,
		})
	if update.Error != nil {
		return update.Error
	}
	if update.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *taskCommandRepo) MarkCommandRetry(ctx context.Context, id uint, errMsg string, nextRetryAt time.Time) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&taskmodel.TaskCommand{}).
		Where("id = ? AND status = ?", id, taskmodel.TaskCommandStatusProcessing).
		Updates(map[string]interface{}{
			"status":        taskmodel.TaskCommandStatusRetry,
			"last_error":    errMsg,
			"next_retry_at": nextRetryAt,
			"updated_at":    now,
		}).Error
}

func (r *taskCommandRepo) MarkCommandFinal(ctx context.Context, id uint, status string, errMsg string) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&taskmodel.TaskCommand{}).
		Where("id = ? AND status IN ?", id, []string{
			taskmodel.TaskCommandStatusPending,
			taskmodel.TaskCommandStatusRetry,
			taskmodel.TaskCommandStatusProcessing,
		}).
		Updates(map[string]interface{}{
			"status":      status,
			"last_error":  errMsg,
			"finished_at": now,
			"updated_at":  now,
		}).Error
}

func (r *taskCommandRepo) MarkCommandCancelled(ctx context.Context, id uint, reason string) error {
	now := time.Now()
	return r.db.WithContext(ctx).
		Model(&taskmodel.TaskCommand{}).
		Where("id = ? AND status IN ?", id, []string{
			taskmodel.TaskCommandStatusPending,
			taskmodel.TaskCommandStatusRetry,
			taskmodel.TaskCommandStatusProcessing,
		}).
		Updates(map[string]interface{}{
			"status":      taskmodel.TaskCommandStatusCancelled,
			"last_error":  reason,
			"finished_at": now,
			"updated_at":  now,
		}).Error
}
