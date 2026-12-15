package initialize

//func InitDB() {
//	c := global.ServerConfig.MysqlInfo
//	url := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
//		c.DbUser,
//		c.DbPassWord,
//		c.DbHost,
//		c.DbPort,
//		c.DbName,
//	)
//
//	newLogger := logger.New(
//		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
//		logger.Config{
//			SlowThreshold: time.Second,   // 慢 SQL 阈值
//			LogLevel:      logger.Silent, // Log level
//			Colorful:      true,          // 彩色打印
//		},
//	)
//
//	// 全局模式
//	var err error
//	global.DB, err = gorm.Open(mysql.Open(url), &gorm.Config{
//		NamingStrategy: schema.NamingStrategy{
//			SingularTable: true,
//		},
//		Logger: newLogger,
//	})
//	if err != nil {
//		panic(err)
//	}
//}
