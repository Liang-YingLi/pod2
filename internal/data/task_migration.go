package data

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"pod2/internal/biz/repo"
)

type TaskMigration struct {
	db *gorm.DB
}

func NewTaskMigrationRepo(database *gorm.DB) repo.TaskMigrationRepo {
	return &TaskMigration{db: database}
}

// MigrateHistoricalTasks moves finished and failed tasks older than two years
// into their history tables.
func (s *TaskMigration) MigrateHistoricalTasks(ctx context.Context) error {
	statements := []string{
		`insert into pod2.history_main_task(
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
		from pod2.main_task
		where create_time < now() - interval 2 year and status in ('Finished', 'Failed');`,
		`delete from pod2.main_task where create_time < now() - interval 2 year and status in ('Finished', 'Failed');`,
		`insert into pod2.history_roller_task(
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
		from pod2.roller_task
		where create_time < now() - interval 2 year and roller_task_status in ('Finished', 'Failed');`,
		`delete from pod2.roller_task where create_time < now() - interval 2 year and roller_task_status in ('Finished', 'Failed');`,
		`insert into pod2.history_tcs_task(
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
		from pod2.tcs_task
		where create_time < now() - interval 2 year and port_task_status in ('Finished', 'Failed');`,
		`delete from pod2.tcs_task where create_time < now() - interval 2 year and port_task_status in ('Finished', 'Failed');`,
		`insert into pod2.history_agv_task(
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
		from pod2.agv_task
		where create_time < now() - interval 2 year and task_status in ('Finished', 'Failed');`,
		`delete from pod2.agv_task where create_time < now() - interval 2 year and task_status in ('Finished', 'Failed');`,
	}

	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i, statement := range statements {
			if err := tx.Exec(statement).Error; err != nil {
				return fmt.Errorf("migration statement %d: %w", i, err)
			}
		}
		return nil
	})
}
