package taskhandler

import (
	"context"
	"time"

	"pod2/log"
)

// RecoverInterruptedTaskCommands 在进程启动时把遗留的 processing 命令改回 retry，
// 保留 attempts，重试次数不会被清零。
func (svc *Service) RecoverInterruptedTaskCommands() {
	if err := svc.taskCommandRepo.ResetProcessingCommands(context.Background(), time.Now()); err != nil {
		log.Logger.Errorf("Reset interrupted task commands failed: %v", err)
	}
}
