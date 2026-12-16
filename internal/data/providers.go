package data

import (
	redislib "github.com/go-redis/redis/v8"
	"github.com/google/wire"
	"gorm.io/gorm"

	"pod2/internal/biz/repo"
	"pod2/internal/data/basedao"
	"pod2/internal/data/redis/redisdao"
	"pod2/internal/data/taskdao"
)

var ProviderSet = wire.NewSet(
	NewAgvRepo,
	NewAlarmInfoRepo,
	NewBufferRepo,
	NewBufferStatusRepo,
	NewDeviceRepo,
	NewDeviceWarningAlarmRepo,
	NewLifterRepo,
	NewLifterStatusRepo,
	NewPortRepo,
	NewRepairAreaRepo,
	NewRollerRepo,
	NewRollerStatusRepo,
	NewTimeLimitRepo,
	NewAgvIdleScheduleTaskRepo,
	NewWorkerRepo,
	NewAgvTaskRepo,
	NewMainTaskSQLRepo,
	NewRollerTaskRepo,
	NewTcsTaskRepo,
	NewMainTaskRepo,
	NewBountyMissionRepo,
	NewTaskStateMachine,
	NewSubtaskCommitRepo,
	NewAgvTransitionRepo,
	NewPortDemandRepo,
	NewTaskMigrationRepo,
	NewAuthRepo,
)

func NewAgvRepo(db *gorm.DB) repo.AgvRepo {
	return basedao.NewAgvDao(db)
}

func NewAlarmInfoRepo(db *gorm.DB) repo.AlarmInfoRepo {
	return basedao.NewAlarmInfoDao(db)
}

func NewBufferRepo(db *gorm.DB) repo.BufferRepo {
	return basedao.NewBufferDao(db)
}

func NewBufferStatusRepo(db *gorm.DB) repo.BufferStatusRepo {
	return basedao.NewBufferStatusDao(db)
}

func NewDeviceRepo(db *gorm.DB) repo.DeviceRepo {
	return basedao.NewDeviceDao(db)
}

func NewDeviceWarningAlarmRepo(db *gorm.DB) repo.DeviceWarningAlarmRepo {
	return basedao.NewDeviceWarningAlarmDao(db)
}

func NewLifterRepo(db *gorm.DB) repo.LifterRepo {
	return basedao.NewLifterDao(db)
}

func NewLifterStatusRepo(db *gorm.DB) repo.LifterStatusRepo {
	return basedao.NewLifterStatusDao(db)
}

func NewPortRepo(db *gorm.DB) repo.PortRepo {
	return basedao.NewPortDao(db)
}

func NewRepairAreaRepo(db *gorm.DB) repo.RepairAreaRepo {
	return basedao.NewRepairAreaDao(db)
}

func NewRollerRepo(db *gorm.DB) repo.RollerRepo {
	return basedao.NewRollerDao(db)
}

func NewRollerStatusRepo(db *gorm.DB) repo.RollerStatusRepo {
	return basedao.NewRollerStatusDao(db)
}

func NewTimeLimitRepo(db *gorm.DB) repo.TimeLimitRepo {
	return basedao.NewTimeLimitDao(db)
}

func NewAgvIdleScheduleTaskRepo(db *gorm.DB) repo.AgvIdleScheduleTaskRepo {
	return taskdao.NewAgvIdleScheduleTaskDao(db)
}

func NewWorkerRepo(db *gorm.DB) repo.WorkerRepo {
	return taskdao.NewWorkerDao(db)
}

func NewAgvTaskRepo(db *gorm.DB) repo.AgvTaskRepo {
	return taskdao.NewAgvtaskdao(db)
}

func NewMainTaskSQLRepo(db *gorm.DB) repo.MainTaskRepo {
	return taskdao.NewMaintaskdao(db)
}

func NewRollerTaskRepo(db *gorm.DB) repo.RollerTaskRepo {
	return taskdao.NewRollertaskdao(db)
}

func NewTcsTaskRepo(db *gorm.DB) repo.TcsTaskRepo {
	return taskdao.NewTcstaskdao(db)
}

func NewBountyMissionRepo(client *redislib.Client) repo.BountyMissionRepo {
	return redisdao.NewBountyMissionDAO(client)
}
