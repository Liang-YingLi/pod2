package db

import (
	"pod2/db/model/basemodel"
	"pod2/db/model/taskmodel"
	"pod2/utils"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

var _db *gorm.DB

func NewDB() *gorm.DB {
	return _db
}

func InitDB() {
	host := utils.DbHost
	port := utils.DbPort
	database := utils.DbName
	username := utils.DbUser
	password := utils.DbPass
	charset := utils.DbCharset

	// 一定要把parseTime=true&loc=Local加上，否则容器时间设置正确了，也无法识别
	dsn := strings.Join([]string{username, ":", password, "@tcp(", host, ":", port, ")/", database, "?charset=" + charset + "&parseTime=true&loc=Local&writeTimeout=60s&readTimeout=60s"}, "")
	Database(dsn)
}

func Database(connString string) {
	var ormLogger logger.Interface
	if gin.Mode() == "debug" {
		ormLogger = logger.Default.LogMode(logger.Info)
	} else {
		ormLogger = logger.Default
	}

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
		panic(err)
	}

	sqlDB, _ := db.DB()
	sqlDB.SetMaxIdleConns(20)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Second * 30)
	_db = db

	migration()
}

func migration() {
	err := _db.Set(`gorm:table_options`, "charset=utf8mb4").AutoMigrate(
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
		&basemodel.DeviceWarningAlarm{},
		&basemodel.AlarmInfo{},
		&basemodel.TimeLimit{},
		&basemodel.RepairArea{},

		// taskModel
		&taskmodel.AgvTask{},
		&taskmodel.Worker{},
		&taskmodel.MainTask{},
		&taskmodel.RollerTask{},
		&taskmodel.TcsTask{},
		&taskmodel.AgvIdleScheduleTask{},
		&taskmodel.HistoryMainTask{},
		&taskmodel.HistoryRollerTask{},
		&taskmodel.HistoryTcsTask{},
		&taskmodel.HistoryAgvTask{},
	)
	if err != nil {
		panic(err)
	}
}
