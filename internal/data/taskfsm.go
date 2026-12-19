package data

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"pod2/internal/biz/repo"
	"pod2/internal/biz/taskfsm"
)

type TaskStateMachine struct {
	db *gorm.DB
}

type taskTable struct {
	table         string
	idField       string
	statusField   string
	parentIDField string
}

var taskTables = map[taskfsm.Entity]taskTable{
	taskfsm.EntityMain:   {table: "main_task", idField: "main_task_id", statusField: "status"},
	taskfsm.EntityAgv:    {table: "agv_task", idField: "agv_task_id", statusField: "task_status"},
	taskfsm.EntityRoller: {table: "roller_task", idField: "roller_task_id", statusField: "roller_task_status", parentIDField: "main_task_id"},
	taskfsm.EntityTcs:    {table: "tcs_task", idField: "tcs_task_id", statusField: "port_task_status", parentIDField: "main_task_id"},
}

func NewTaskStateMachine(database *gorm.DB) taskfsm.StateMachine {
	return &TaskStateMachine{db: database}
}

func (s *TaskStateMachine) FireMain(ctx context.Context, id string, event taskfsm.Event, fields map[string]interface{}) (taskfsm.Result, error) {
	return s.fireTransaction(ctx, taskfsm.EntityMain, id, event, fields)
}

func (s *TaskStateMachine) FireAgv(ctx context.Context, id string, event taskfsm.Event, fields map[string]interface{}) (taskfsm.Result, error) {
	return s.fireTransaction(ctx, taskfsm.EntityAgv, id, event, fields)
}

func (s *TaskStateMachine) FireRoller(ctx context.Context, id string, event taskfsm.Event, fields map[string]interface{}) (taskfsm.Result, error) {
	return s.fireTransaction(ctx, taskfsm.EntityRoller, id, event, fields)
}

func (s *TaskStateMachine) FireTcs(ctx context.Context, id string, event taskfsm.Event, fields map[string]interface{}) (taskfsm.Result, error) {
	return s.fireTransaction(ctx, taskfsm.EntityTcs, id, event, fields)
}

func (s *TaskStateMachine) fireTransaction(ctx context.Context, entity taskfsm.Entity, id string, event taskfsm.Event, fields map[string]interface{}) (taskfsm.Result, error) {
	var result taskfsm.Result
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		result, err = fire(tx, entity, id, event, fields)
		return err
	})
	return result, err
}

// fire 在事务内锁定任务行，并在需要时锁定父主任务行，确认允许后按当前状态做条件更新。
func fire(tx *gorm.DB, entity taskfsm.Entity, id string, event taskfsm.Event, fields map[string]interface{}) (taskfsm.Result, error) {
	meta, ok := taskTables[entity]
	if !ok {
		return taskfsm.Result{}, fmt.Errorf("unknown task entity: %d", entity)
	}

	var current string
	var parentTaskID string
	selectFields := meta.statusField
	scanTargets := []interface{}{&current}
	if meta.parentIDField != "" {
		selectFields += ", " + meta.parentIDField
		scanTargets = append(scanTargets, &parentTaskID)
	}
	query := fmt.Sprintf("SELECT %s FROM %s WHERE %s = ? FOR UPDATE", selectFields, meta.table, meta.idField)
	if err := tx.Raw(query, id).Row().Scan(scanTargets...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return taskfsm.Result{Entity: entity.String(), TaskID: id, Event: event}, repo.ErrNotFound
		}
		return taskfsm.Result{Entity: entity.String(), TaskID: id, Event: event}, err
	}

	to, ok := taskfsm.Next(entity, current, event)
	result := taskfsm.Result{Entity: entity.String(), TaskID: id, Event: event, From: current, To: to}
	if !ok {
		result.Ignored = true
		return result, nil
	}
	if event == taskfsm.EvAllFloorsFinished && meta.parentIDField != "" {
		if parentTaskID == "" {
			result.Ignored = true
			return result, nil
		}
		var mainStatus string
		if err := tx.Raw("SELECT status FROM main_task WHERE main_task_id = ? FOR UPDATE", parentTaskID).Row().Scan(&mainStatus); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return result, repo.ErrNotFound
			}
			return result, err
		}
		if !taskfsm.AcceptsDeviceDocking(mainStatus) {
			result.Ignored = true
			return result, nil
		}
	}

	updates := map[string]interface{}{
		meta.statusField: to,
		"update_time":    time.Now(),
	}
	for key, value := range fields {
		if key != meta.statusField {
			updates[key] = value
		}
	}

	update := tx.Table(meta.table).
		Where(fmt.Sprintf("%s = ? AND %s = ?", meta.idField, meta.statusField), id, current).
		Updates(updates)
	if update.Error != nil {
		return result, update.Error
	}
	if update.RowsAffected > 0 {
		result.Applied = true
		return result, nil
	}
	if to == current {
		// 同状态迁移，MySQL 可能返回 0 行
		result.Applied = true
		return result, nil
	}
	result.Conflict = true
	return result, nil
}
