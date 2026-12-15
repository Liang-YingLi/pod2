package impl

import (
	"gorm.io/gorm"
	"pod2/db/model/taskmodel"
	v1 "pod2/service/webui/task/dao/v1"
)

type DaoImpl struct {
	db *gorm.DB
}

func NewDaoImpl(db *gorm.DB) v1.Dao { return &DaoImpl{db: db} }

func (d *DaoImpl) GetMainTaskList(taskID string, agvID string) (*[]*taskmodel.MainTask, error) {
	var mainTaskList []*taskmodel.MainTask
	var db *gorm.DB
	if taskID != "" && agvID != "" {
		// 当 taskId 和 agvId 都不为空时，当 maintask.status 为 raw 时排在最前面，其余情况按时间降序排列

		db = d.db.Model(&taskmodel.MainTask{}).
			Where("main_task_id =? AND agv_id =?", taskID, agvID).
			Order("CASE WHEN status = 'raw' THEN 0 ELSE 1 END ASC, rcs_start_time DESC").
			Find(&mainTaskList)
	} else if taskID != "" || agvID != "" {
		// 当 taskId 或 agvId 不为空时，当 maintask.status 为 raw 时排在最前面，其余情况按时间降序排列

		db = d.db.Model(&taskmodel.MainTask{}).
			Where("main_task_id =? or agv_id =?", taskID, agvID).
			Order("CASE WHEN status = 'raw' THEN 0 ELSE 1 END ASC, rcs_start_time DESC").
			Find(&mainTaskList)
	} else {
		// 当 taskId 和 agvId 都为空时，当 maintask.status 为 raw 时排在最前面，其余情况按时间降序排列
		db = d.db.Model(&taskmodel.MainTask{}).
			Order("CASE WHEN status = 'raw' THEN 0 ELSE 1 END ASC, rcs_start_time DESC").
			Find(&mainTaskList)
	}

	if db.Error != nil {
		return nil, db.Error
	}

	return &mainTaskList, nil
}
