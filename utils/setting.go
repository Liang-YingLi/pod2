package utils

import (
	"gopkg.in/ini.v1"
	"os"
	"path/filepath"
)

var (
	AppMode  string
	HTTPPort string

	Db        string
	DbHost    string
	DbPort    string
	DbUser    string
	DbPass    string
	DbName    string
	RedisHost string
	RedisPort string

	UseUUID   string
	DbCharset string

	RcsIP    string // RCS的IP地址
	RcsPort  string // RCS端口
	RcsToken string // RCS的token

	RollerIP   string // Roller 的IP地址【需改为从数据库从获取】
	RollerPort string // Roller的端口

	TcsIP   string
	TcsPort string

	BufferIP   string
	BufferPort string

	LifterIP   string
	LifterPort string

	MiddlewareSystemPort string

	BountyBaseCount float64
	PriorityOne     float64
	PriorityTwo     float64
	PriorityThree   float64
	PriorityBase    float64 //默认优先级 1

	Load       int
	UnLoad     int
	LeftInput  int
	RightInput int
)

func init() {
	currentDir, errPath := os.Getwd() // 获取当前目录
	if errPath != nil {
		panic("Failed to obtain the absolute path of the current directory" + errPath.Error())
	}

	var configFilePath string
	configFilePath = filepath.Join(currentDir, "config", "config.ini") // 获取配置文件

	if _, err := os.Stat(configFilePath); os.IsNotExist(err) {
		parentDir := filepath.Dir(currentDir)                             // 获取上一级目录
		configFilePath = filepath.Join(parentDir, "config", "config.ini") // 获取配置文件
	}

	file, err := ini.Load(configFilePath)
	if err != nil {
		panic("配置文件读取错误,请检查文件路径:" + err.Error())
	}
	LoadServer(file)
	LoadData(file)
	LoadGlobal(file)
	LoadConfig(file)

}

func LoadServer(file *ini.File) {
	AppMode = file.Section("server").Key("AppMode").MustString("debug")
	HTTPPort = file.Section("server").Key("HTTPPort").MustString("3000")
}

func LoadData(file *ini.File) {

	Db = file.Section("database").Key("Db").MustString("mysql")
	DbHost = file.Section("database").Key("DbHost").MustString("127.0.0.1")
	DbPort = file.Section("database").Key("DbPort").MustString("3306")
	DbUser = file.Section("database").Key("DbUser").MustString("root")
	DbPass = file.Section("database").Key("DbPassWord").MustString("123456")
	DbName = file.Section("database").Key("DbName").MustString("pod2_temp")
	RedisHost = file.Section("database").Key("RedisHost").MustString("127.0.0.1")
	RedisPort = file.Section("database").Key("RedisPort").MustString("6379")

	UseUUID = file.Section("database").Key("UseUUId").MustString("true")
	DbCharset = file.Section("database").Key("DbCharset").MustString("utf8mb4")

}

func LoadGlobal(file *ini.File) {
	RcsIP = file.Section("global").Key("RcsIP").MustString("127.0.0.1")
	RcsPort = file.Section("global").Key("RcsPort").MustString("8000")
	RcsToken = file.Section("global").Key("RcsToken").MustString("eyJraWQiOiJhcHBUb2tlbiIsInR5cCI6IkpXVCIsImFsZyI6IkhTMjU2In0.eyJhdWQiOlsiNjQ5YTU0ZDk5ZDNjNTIyOWY1ZGZlYmNhIiwiV0VCIl19.qXZomq4o0YwYzKZkE7bXeFaAYyQaNKaHudHgIowDY7k")
	RollerIP = file.Section("global").Key("RollerIP").MustString("127.0.0.1")
	RollerPort = file.Section("global").Key("RollerPort").MustString("8000")
	BufferIP = file.Section("global").Key("BufferIP").MustString("127.0.0.1")
	BufferPort = file.Section("global").Key("BufferPort").MustString("8000")
	LifterIP = file.Section("global").Key("LifterIP").MustString("127.0.0.1")
	LifterPort = file.Section("global").Key("LifterPort").MustString("8000")
	TcsIP = file.Section("global").Key("TcsIP").MustString("127.0.0.1")
	TcsPort = file.Section("global").Key("TcsPort").MustString("8000")
	MiddlewareSystemPort = file.Section("global").Key("MiddlewareSystemPort").MustString("8000")

	BountyBaseCount = file.Section("global").Key("BountyBaseCount").MustFloat64(100)
	PriorityOne = file.Section("global").Key("PriorityOne").MustFloat64(1)
	PriorityTwo = file.Section("global").Key("PriorityTwo").MustFloat64(2)
	PriorityThree = file.Section("global").Key("PriorityThree").MustFloat64(3)
	PriorityBase = file.Section("global").Key("PriorityBase").MustFloat64(1)

}

func LoadConfig(file *ini.File) {
	Load = file.Section("config").Key("Load").MustInt(1)
	UnLoad = file.Section("config").Key("UnLoad").MustInt(0)
	LeftInput = file.Section("config").Key("LeftInput").MustInt(1)
	RightInput = file.Section("config").Key("RightInput").MustInt(0)

}
