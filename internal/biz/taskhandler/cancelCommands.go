package taskhandler

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"pod2/internal/model/taskmodel"
	"pod2/log"
)

const commandBatchLimit = 50

// ProcessCancelCommands 是补偿重试流程，每条取消命令独立重试，attempts 是唯一重试计数：
// 1) 只扫 stage=cancel、status=pending/retry、next_retry_at<=now 的命令；
// 2) StartCommand 条件抢占并 attempts+1，满 3 次的命令直接 manual_required；
// 3) 取消成功：恢复健康侧设备（payload.restoreEnable）、标 succeeded、重新对账锁；
// 4) 取消失败且 attempts<3：标 retry，next_retry_at=now+attempts 秒；
// 5) 取消失败且 attempts>=3：标 manual_required，不再自动重试；
// 6) 进程重启时 recovery 把 processing 改回 retry，attempts 不清零。
func (svc *Service) ProcessCancelCommands() {
	ctx := context.Background()
	now := time.Now()
	commands, err := svc.taskCommandRepo.ListDueCommandsByStage(ctx, taskmodel.TaskCommandStageCancel, now, commandBatchLimit)
	if err != nil {
		log.Logger.Errorf("List due cancel commands failed: %v", err)
		return
	}

	var wg sync.WaitGroup
	for _, command := range commands {
		// 重启恢复后 attempts 可能已经是 3，直接转人工。
		if command.Attempts >= taskmodel.TaskCommandDefaultMaxAttempts {
			if err := svc.taskCommandRepo.MarkCommandFinal(ctx, command.ID, taskmodel.TaskCommandStatusManualRequired,
				"command interrupted after final attempt"); err != nil {
				log.Logger.Errorf("Finalize exhausted cancel command %d failed: %v", command.ID, err)
			} else {
				svc.reconcileCancelCompletion(command.MainTaskID)
			}
			continue
		}
		// 条件抢占并 attempts+1，防止同一取消命令被重复执行。
		started, startErr := svc.taskCommandRepo.StartCommand(ctx, command.ID, now)
		if startErr != nil {
			log.Logger.Errorf("Start cancel command %d failed: %v", command.ID, startErr)
			continue
		}
		if !started {
			continue
		}
		wg.Add(1)
		go func(cmd taskmodel.TaskCommand) {
			defer wg.Done()
			var commandErr error
			switch cmd.Action {
			case taskmodel.TaskCommandActionCancelRoller:
				if err := svc.roller.CancelRollerTaskByCode(cmd.TargetID, cmd.IdempotencyCode); err != nil {
					commandErr = fmt.Errorf("cancel roller task %s: %w", cmd.IdempotencyCode, err)
				}
			case taskmodel.TaskCommandActionCancelTcs:
				mainTask, err := svc.mainTaskRepo.GetMainTaskByID(cmd.MainTaskID)
				if err != nil {
					commandErr = fmt.Errorf("load main task %s: %w", cmd.MainTaskID, err)
				} else if err := svc.tcs.CancelTcsTask(mainTask); err != nil {
					commandErr = fmt.Errorf("cancel tcs task %s: %w", cmd.IdempotencyCode, err)
				}
			case taskmodel.TaskCommandActionCancelAgv:
				if err := svc.rcs.CancelRcsTask(cmd.IdempotencyCode); err != nil {
					commandErr = fmt.Errorf("cancel agv task %s: %w", cmd.IdempotencyCode, err)
				}
			default:
				commandErr = fmt.Errorf("unsupported cancel command action %s", cmd.Action)
			}

			attempts := cmd.Attempts + 1
			if commandErr == nil {
				// 只有取消成功才恢复健康侧设备。
				var meta cancelCommandMeta
				if cmd.Payload != "" {
					_ = json.Unmarshal([]byte(cmd.Payload), &meta)
				}
				if meta.RestoreEnable {
					if err := svc.setDeviceEnabled(meta.DeviceType, meta.DeviceID, true); err != nil {
						log.Logger.Errorf("Restore device after cancel command %d failed: %v", cmd.ID, err)
						commandErr = err
					}
				}
				if commandErr == nil {
					if markErr := svc.taskCommandRepo.MarkCommandSucceeded(ctx, cmd.ID, ""); markErr != nil {
						log.Logger.Errorf("Mark task command %d succeeded failed: %v", cmd.ID, markErr)
					} else {
						svc.reconcileCancelCompletion(cmd.MainTaskID)
					}
					return
				}
			}

			if attempts >= taskmodel.TaskCommandDefaultMaxAttempts {
				if markErr := svc.taskCommandRepo.MarkCommandFinal(ctx, cmd.ID, taskmodel.TaskCommandStatusManualRequired,
					commandErr.Error()); markErr != nil {
					log.Logger.Errorf("Mark task command %d final failed: %v", cmd.ID, markErr)
				} else {
					log.Logger.Errorf("Task command %d (%s, main task %s) failed after %d attempts: %s",
						cmd.ID, cmd.Action, cmd.MainTaskID, attempts, taskmodel.TaskCommandStatusManualRequired)
					svc.reconcileCancelCompletion(cmd.MainTaskID)
				}
				return
			}

			nextRetryAt := time.Now().Add(time.Duration(attempts) * time.Second)
			if markErr := svc.taskCommandRepo.MarkCommandRetry(ctx, cmd.ID, commandErr.Error(), nextRetryAt); markErr != nil {
				log.Logger.Errorf("Mark task command %d retry failed: %v", cmd.ID, markErr)
				return
			}
			log.Logger.Warnf("Task command %d (%s, main task %s) attempt %d/%d failed: %v; retry at %s",
				cmd.ID, cmd.Action, cmd.MainTaskID, attempts,
				taskmodel.TaskCommandDefaultMaxAttempts, commandErr, nextRetryAt.Format(time.RFC3339))
		}(command)
	}
	wg.Wait()
}
