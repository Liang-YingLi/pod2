package data

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"pod2/internal/biz/repo"
	"pod2/taskstatus"
)

const historicalTaskBatchSize = 500

var terminalMainTaskStatuses = []string{taskstatus.MainTaskFinished, taskstatus.Failed}

type TaskMigration struct {
	db *gorm.DB
}

func NewTaskMigrationRepo(database *gorm.DB) repo.TaskMigrationRepo {
	return &TaskMigration{db: database}
}

// MigrateHistoricalTasks moves completed main-task aggregates whose last update is older than one month into the history tables.
func (s *TaskMigration) MigrateHistoricalTasks(ctx context.Context) error {
	for {
		moved, err := s.migrateHistoricalTaskBatch(ctx)
		if err != nil {
			return err
		}
		if !moved {
			return nil
		}
	}
}

func (s *TaskMigration) migrateHistoricalTaskBatch(ctx context.Context) (bool, error) {
	moved := false
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var mainTaskIDs []string
		if err := tx.Raw(selectHistoricalMainTaskIDsSQL, terminalMainTaskStatuses, historicalTaskBatchSize).Scan(&mainTaskIDs).Error; err != nil {
			return err
		}
		if len(mainTaskIDs) == 0 {
			return nil
		}

		for _, statement := range historicalTaskMigrationStatements {
			if err := tx.Exec(statement.sql, mainTaskIDs).Error; err != nil {
				return fmt.Errorf("migration statement %s: %w", statement.name, err)
			}
		}

		moved = true
		return nil
	})
	if err != nil {
		return false, err
	}
	return moved, nil
}

const selectHistoricalMainTaskIDsSQL = `
SELECT main_task_id
FROM main_task
WHERE status IN ?
  AND update_time < NOW() - INTERVAL 1 MONTH
ORDER BY update_time, id
LIMIT ?
FOR UPDATE SKIP LOCKED`

type migrationStatement struct {
	name string
	sql  string
}

var historicalTaskMigrationStatements = []migrationStatement{
	{
		name: "insert history_main_task",
		sql: `insert into history_main_task(
			id,
			main_task_id,
			status,
			cancel_reason,
			task_type,
			device_id,
			port_id,
			agv_id,
			roller_id,
			floors,
			caller,
			port_floor,
			execute_floors,
			agv_task_id,
			rcs_uuid,
			roller_task_id,
			roller_task_from,
			tcs_task_id,
			tcs_task_from,
			task_cancel_status,
			repeat_count,
			priority,
			bounty_count,
			rcs_start_time,
			docking_start,
			create_time,
			update_time,
			deleted_time
		)
		select
			id,
			main_task_id,
			status,
			cancel_reason,
			task_type,
			device_id,
			port_id,
			agv_id,
			roller_id,
			floors,
			caller,
			port_floor,
			execute_floors,
			agv_task_id,
			rcs_uuid,
			roller_task_id,
			roller_task_from,
			tcs_task_id,
			tcs_task_from,
			task_cancel_status,
			repeat_count,
			priority,
			bounty_count,
			rcs_start_time,
			docking_start,
			create_time,
			update_time,
			deleted_time
		from main_task
		where main_task_id in ?`,
	},
	{
		name: "insert history_roller_task",
		sql: `insert into history_roller_task(
			id,
			roller_task_id,
			roller_task_status,
			roller_task_type,
			roller_id,
			main_task_id,
			finish_floors,
			execute_floors,
			create_time,
			update_time,
			deleted_time
		)
		select
			id,
			roller_task_id,
			roller_task_status,
			roller_task_type,
			roller_id,
			main_task_id,
			finish_floors,
			execute_floors,
			create_time,
			update_time,
			deleted_time
		from roller_task
		where main_task_id in ?`,
	},
	{
		name: "insert history_tcs_task",
		sql: `insert into history_tcs_task(
			id,
			tcs_task_id,
			device_id,
			device_type,
			port_id,
			port_task_status,
			port_task_type,
			task_status,
			execute_floors,
			finish_floors,
			main_task_id,
			create_time,
			update_time,
			deleted_time
		)
		select
			id,
			tcs_task_id,
			device_id,
			device_type,
			port_id,
			port_task_status,
			port_task_type,
			task_status,
			execute_floors,
			finish_floors,
			main_task_id,
			create_time,
			update_time,
			deleted_time
		from tcs_task
		where main_task_id in ?`,
	},
	{
		name: "insert history_agv_task",
		sql: `insert into history_agv_task(
			id,
			agv_task_id,
			agv_code,
			priority,
			task_status,
			task_type,
			start_time,
			manual_repair_position,
			from_position,
			to_position,
			path,
			main_task_id,
			create_time,
			arrival_time,
			update_time,
			deleted_time
		)
		select
			id,
			agv_task_id,
			agv_code,
			priority,
			task_status,
			task_type,
			start_time,
			manual_repair_position,
			from_position,
			to_position,
			path,
			main_task_id,
			create_time,
			arrival_time,
			update_time,
			deleted_time
		from agv_task
		where main_task_id in ?`,
	},
	{
		name: "delete roller_task",
		sql:  `delete from roller_task where main_task_id in ?`,
	},
	{
		name: "delete tcs_task",
		sql:  `delete from tcs_task where main_task_id in ?`,
	},
	{
		name: "delete agv_task",
		sql:  `delete from agv_task where main_task_id in ?`,
	},
	{
		name: "delete main_task",
		sql:  `delete from main_task where main_task_id in ?`,
	},
}
