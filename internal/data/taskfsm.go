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

func NewTaskStateMachine(database *gorm.DB) taskfsm.StateMachine {
	return &TaskStateMachine{db: database}
}

func (s *TaskStateMachine) FireMain(ctx context.Context, id string, event taskfsm.Event, fields map[string]interface{}) (taskfsm.Result, error) {
	return s.fireTransaction(ctx, taskfsm.MainMachine(), id, event, fields)
}

func (s *TaskStateMachine) FireAgv(ctx context.Context, id string, event taskfsm.Event, fields map[string]interface{}) (taskfsm.Result, error) {
	return s.fireTransaction(ctx, taskfsm.AgvMachine(), id, event, fields)
}

func (s *TaskStateMachine) FireRoller(ctx context.Context, id string, event taskfsm.Event, fields map[string]interface{}) (taskfsm.Result, error) {
	return s.fireTransaction(ctx, taskfsm.RollerMachine(), id, event, fields)
}

func (s *TaskStateMachine) FireTcs(ctx context.Context, id string, event taskfsm.Event, fields map[string]interface{}) (taskfsm.Result, error) {
	return s.fireTransaction(ctx, taskfsm.TcsMachine(), id, event, fields)
}

func (s *TaskStateMachine) fireTransaction(ctx context.Context, m *taskfsm.Machine, id string, event taskfsm.Event, fields map[string]interface{}) (taskfsm.Result, error) {
	if s.db == nil {
		return taskfsm.Result{}, errors.New("taskfsm: database is not initialized")
	}
	var result taskfsm.Result
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		result, err = fire(tx, m, id, event, fields)
		return err
	})
	return result, err
}

// fire performs one guarded compare-and-swap transition inside tx.
// It locks the task row, checks the current status, then updates only when the
// old status still matches. It never performs external calls.
func fire(tx *gorm.DB, m *taskfsm.Machine, id string, event taskfsm.Event, fields map[string]interface{}) (taskfsm.Result, error) {
	var current string
	query := fmt.Sprintf("SELECT %s FROM %s WHERE %s = ? FOR UPDATE", m.StatusField, m.Table, m.IDField)
	if err := tx.Raw(query, id).Row().Scan(&current); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return taskfsm.Result{Entity: m.Entity, TaskID: id, Event: event}, repo.ErrNotFound
		}
		return taskfsm.Result{Entity: m.Entity, TaskID: id, Event: event}, err
	}

	to, ok := m.Next(current, event)
	res := taskfsm.Result{Entity: m.Entity, TaskID: id, Event: event, From: current, To: to}
	if !ok {
		res.Ignored = true
		return res, nil
	}

	updates := map[string]interface{}{
		m.StatusField: to,
		"update_time": time.Now(),
	}
	for key, value := range fields {
		if key == m.StatusField {
			continue
		}
		updates[key] = value
	}

	update := tx.Table(m.Table).
		Where(statusWhere(m.IDField, m.StatusField), id, current).
		Updates(updates)
	if err := update.Error; err != nil {
		return res, err
	}

	if update.RowsAffected == 0 {
		// The row is locked, so a concurrent writer cannot have changed the
		// status. A zero count here means the transition was a self-transition
		// and update_time has only second precision in MySQL.
		if to == current {
			res.Applied = true
			return res, nil
		}
		res.Conflict = true
		return res, nil
	}
	res.Applied = true
	return res, nil
}

func statusWhere(idField, statusField string) string {
	return fmt.Sprintf("%s = ? AND %s = ?", idField, statusField)
}
