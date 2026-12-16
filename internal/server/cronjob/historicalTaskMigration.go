package cronjob

import (
	"context"

	"pod2/log"
)

func (svc *Service) HistoricalTaskMigration() {
	log.Logger.Infof("HistoricalTaskMigration start")
	if err := svc.taskMigrationRepo.MigrateHistoricalTasks(context.Background()); err != nil {
		log.Logger.Errorf("HistoricalTaskMigration err: %v", err)
		return
	}
	log.Logger.Infof("HistoricalTaskMigration end successfully")
}
