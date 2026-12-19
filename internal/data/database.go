package data

import (
	"strings"
	"time"

	"pod2/internal/model/basemodel"
	"pod2/internal/model/taskmodel"
	podmetrics "pod2/internal/pkg/metrics"
	"pod2/utils"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

func Open() (*gorm.DB, func(), error) {
	host := utils.DbHost
	port := utils.DbPort
	database := utils.DbName
	username := utils.DbUser
	password := utils.DbPass
	charset := utils.DbCharset

	// 一定要把parseTime=true&loc=Local加上，否则容器时间设置正确了，也无法识别
	dsn := strings.Join([]string{username, ":", password, "@tcp(", host, ":", port, ")/", database, "?charset=" + charset + "&parseTime=true&loc=Local&writeTimeout=60s&readTimeout=60s"}, "")
	return open(dsn)
}

func Database(connString string) {
	_, cleanup, err := open(connString)
	if err != nil {
		panic(err)
	}
	cleanup()
}

func open(connString string) (*gorm.DB, func(), error) {
	gormLogLevel := logger.Warn
	if strings.EqualFold(utils.AppMode, "debug") {
		gormLogLevel = logger.Info
	}
	ormLogger := newGormLogger(gormLogLevel, utils.SlowThreshold)

	db, err := gorm.Open(mysql.New(mysql.Config{
		DSN:                       connString, // DSN data source name
		DefaultStringSize:         256,        // string 类型字段的默认长度
		DisableDatetimePrecision:  true,       // 禁用 datetime 精度，MySQL 5.6 之前的数据库不支持
		DontSupportRenameIndex:    true,       // 重命名索引时采用删除并新建的方式，MySQL 5.7 之前的数据库和 MariaDB 不支持重命名索引
		DontSupportRenameColumn:   true,       // 用 `change` 重命名列，MySQL 8 之前的数据库和 MariaDB 不支持重命名列
		SkipInitializeWithVersion: false,      // 根据版本自动配置
	}), &gorm.Config{
		Logger: ormLogger,
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true, // 是否开启单数表名
		},
	})
	if err != nil {
		return nil, nil, err
	}

	sqlDB, _ := db.DB()
	sqlDB.SetMaxIdleConns(20)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Second * 30)
	podmetrics.RegisterDBStats(sqlDB)

	if err := migration(db); err != nil {
		_ = sqlDB.Close()
		return nil, nil, err
	}

	return db, func() { _ = sqlDB.Close() }, nil
}

func migration(db *gorm.DB) error {
	if err := db.Set(`gorm:table_options`, "charset=utf8mb4").AutoMigrate(
		//baseModel
		&basemodel.Device{},
		basemodel.Port{},
		&basemodel.Agv{},
		&basemodel.Roller{},
		&basemodel.Buffer{},
		&basemodel.Lifter{},
		&basemodel.RollerStatus{},
		&basemodel.BufferStatus{},
		&basemodel.LifterStatus{},
		&basemodel.AlarmRule{},
		&basemodel.AlarmRecord{},
		&basemodel.TimeLimit{},
		&basemodel.RepairArea{},
		&basemodel.SysUser{},
		&basemodel.SysAuditLog{},

		// taskModel
		&taskmodel.AgvTask{},
		&taskmodel.Worker{},
		&taskmodel.MainTask{},
		&taskmodel.RollerTask{},
		&taskmodel.TcsTask{},
		&taskmodel.AgvIdleScheduleTask{},
		&taskmodel.TaskCommand{},
		&taskmodel.HistoryMainTask{},
		&taskmodel.HistoryRollerTask{},
		&taskmodel.HistoryTcsTask{},
		&taskmodel.HistoryAgvTask{},
	); err != nil {
		return err
	}
	return seedAlarmRules(db)
}
