package repo

import "context"

type TaskMigrationRepo interface {
	MigrateHistoricalTasks(ctx context.Context) error
}
