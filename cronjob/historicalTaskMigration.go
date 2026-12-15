package cronjob

import (
	"pod2/db"
	"pod2/log"
)

// todo delete方案, 磁盘空间不会得到释放，只是mysql标记为不使用而已。待线上观察，再考虑是否使用alter table或optimize table
func HistoricalTaskMigration() {
	log.Logger.Infof("HistoricalTaskMigration start")

	tx := db.NewDB().Begin() // 开启事务
	defer func() {           // 防止断电后，表锁住套牢
		if err := recover(); err != nil {
			log.Logger.Errorf("HistoricalTaskMigration recover err: %v", err)
			tx.Rollback()
			return
		}
	}()

	// MainTask表迁移。两张表字段顺序要手动指定相对应上，用*无法自动对应
	sqlForInsertHistoryMainTask := `insert into pod2.history_main_task(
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
								   where create_time < now() - interval 2 year and status in ('Finished', 'Failed');`
	// Exec：原生sql、CreateInBatches：大量数据批量处理时使用(这里没这么多数据)
	if dbObject := tx.Exec(sqlForInsertHistoryMainTask); dbObject.Error != nil { // 注意: 使用开启事务的变量tx才行
		log.Logger.Errorf("sqlForInsertHistoryMainTask err: %v", dbObject.Error)
		tx.Rollback()
		return
	}
	sqlForDeleteHistoryMainTask := `delete from pod2.main_task where create_time < now() - interval 2 year and status in ('Finished', 'Failed');`
	if dbObject := tx.Exec(sqlForDeleteHistoryMainTask); dbObject.Error != nil { // 注意: 使用开启事务的变量tx才行
		log.Logger.Errorf("sqlForDeleteHistoryMainTask err: %v", dbObject.Error)
		tx.Rollback()
		return
	}

	// RollerTask表迁移
	sqlForInsertHistoryRollerTask := `insert into pod2.history_roller_task (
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
									 where create_time < now() - interval 2 year and roller_task_status in ('Finished', 'Failed');`
	if dbObject := tx.Exec(sqlForInsertHistoryRollerTask); dbObject.Error != nil { // 注意: 使用开启事务的变量tx才行
		log.Logger.Errorf("sqlForInsertHistoryRollerTask err: %v", dbObject.Error)
		tx.Rollback()
		return
	}
	sqlForDeleteHistoryRollerTask := "delete from pod2.roller_task where create_time < now() - interval 2 year and roller_task_status in ('Finished', 'Failed');"
	if dbObject := tx.Exec(sqlForDeleteHistoryRollerTask); dbObject.Error != nil { // 注意: 使用开启事务的变量tx才行
		log.Logger.Errorf("sqlForDeleteHistoryRollerTask err: %v", dbObject.Error)
		tx.Rollback()
		return
	}

	// TcsTask表迁移
	sqlForInsertHistoryTcsTask := `insert into pod2.history_tcs_task (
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
								where create_time < now() - interval 2 year and port_task_status in ('Finished', 'Failed');`
	if dbObject := tx.Exec(sqlForInsertHistoryTcsTask); dbObject.Error != nil { // 注意: 使用开启事务的变量tx才行
		log.Logger.Errorf("sqlForInsertHistoryTcsTask err: %v", dbObject.Error)
		tx.Rollback()
		return
	}
	sqlForDeleteHistoryTcsTask := `delete from pod2.tcs_task where create_time < now() - interval 2 year and port_task_status in ('Finished', 'Failed');`
	if dbObject := tx.Exec(sqlForDeleteHistoryTcsTask); dbObject.Error != nil { // 注意: 使用开启事务的变量tx才行
		log.Logger.Errorf("sqlForDeleteHistoryTcsTask err: %v", dbObject.Error)
		tx.Rollback()
		return
	}

	// AgvTask表迁移
	sqlForInsertHistoryAgvTask := `insert into pod2.history_agv_task (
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
								where create_time < now() - interval 2 year and task_status in ('Finished', 'Failed');`
	if dbObject := tx.Exec(sqlForInsertHistoryAgvTask); dbObject.Error != nil { // 注意: 使用开启事务的变量tx才行
		log.Logger.Errorf("sqlForInsertHistoryTcsTask err: %v", dbObject.Error)
		tx.Rollback()
		return
	}
	sqlForDeleteHistoryAgvTask := `delete from pod2.agv_task where create_time < now() - interval 2 year and task_status in ('Finished', 'Failed');`
	if dbObject := tx.Exec(sqlForDeleteHistoryAgvTask); dbObject.Error != nil { // 注意: 使用开启事务的变量tx才行
		log.Logger.Errorf("sqlForDeleteHistoryTcsTask err: %v", dbObject.Error)
		tx.Rollback()
		return
	}

	tx.Commit() // 手动提交事务
	log.Logger.Infof("HistoricalTaskMigration end successfully")
}
