package repo

import (
	"context"
	"time"

	"pod2/internal/model/taskmodel"
)

type TaskCommandRepo interface {
	CreateCommands(ctx context.Context, commands []taskmodel.TaskCommand) error
	GetCommandsByMainTask(ctx context.Context, mainTaskID string) ([]taskmodel.TaskCommand, error)
	ListDueCommandsByStage(ctx context.Context, stage string, now time.Time, limit int) ([]taskmodel.TaskCommand, error)
	ResetProcessingCommands(ctx context.Context, now time.Time) error
	StartCommand(ctx context.Context, id uint, now time.Time) (bool, error)
	MarkCommandSucceeded(ctx context.Context, id uint, result string) error
	MarkCommandRetry(ctx context.Context, id uint, errMsg string, nextRetryAt time.Time) error
	MarkCommandFinal(ctx context.Context, id uint, status string, errMsg string) error
	MarkCommandCancelled(ctx context.Context, id uint, reason string) error
}
