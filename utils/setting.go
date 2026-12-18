package utils

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

var (
	BaseDir string

	AppMode  string
	HTTPPort string

	Db            string
	DbHost        string
	DbPort        string
	DbUser        string
	DbPass        string
	DbName        string
	SlowThreshold time.Duration
	RedisHost     string
	RedisPort     string
	JwtSecret     string

	UseUUID   string
	DbCharset string

	RcsIP    string // RCS的IP地址
	RcsPort  string // RCS端口
	RcsToken string // RCS的token

	RollerIP   string // Roller 的IP地址【需改为从数据库从获取】
	RollerPort string // Roller 的端口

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
	NgUnLoad   int
	LeftInput  int
	RightInput int
)

type serverConfig struct {
	AppMode  string `yaml:"appMode"`
	HTTPPort string `yaml:"httpPort"`
}

type databaseConfig struct {
	Db            string `yaml:"db"`
	DbHost        string `yaml:"dbHost"`
	DbPort        string `yaml:"dbPort"`
	DbUser        string `yaml:"dbUser"`
	DbPassWord    string `yaml:"dbPassword"`
	DbName        string `yaml:"dbName"`
	SlowThreshold string `yaml:"slowThreshold"`
	RedisHost     string `yaml:"redisHost"`
	RedisPort     string `yaml:"redisPort"`
	UseUUID       string `yaml:"useUUID"`
	DbCharset     string `yaml:"dbCharset"`
}

type globalConfig struct {
	RcsIP                string  `yaml:"rcsIP"`
	RcsPort              string  `yaml:"rcsPort"`
	RcsToken             string  `yaml:"rcsToken"`
	RollerIP             string  `yaml:"rollerIP"`
	RollerPort           string  `yaml:"rollerPort"`
	BufferIP             string  `yaml:"bufferIP"`
	BufferPort           string  `yaml:"bufferPort"`
	LifterIP             string  `yaml:"lifterIP"`
	LifterPort           string  `yaml:"lifterPort"`
	TcsIP                string  `yaml:"tcsIP"`
	TcsPort              string  `yaml:"tcsPort"`
	MiddlewareSystemPort string  `yaml:"middlewareSystemPort"`
	BountyBaseCount      float64 `yaml:"bountyBaseCount"`
	PriorityOne          float64 `yaml:"priorityOne"`
	PriorityTwo          float64 `yaml:"priorityTwo"`
	PriorityThree        float64 `yaml:"priorityThree"`
	PriorityBase         float64 `yaml:"priorityBase"`
}

type configConfig struct {
	Load       int `yaml:"load"`
	UnLoad     int `yaml:"unLoad"`
	NgUnLoad   int `yaml:"ngUnLoad"`
	LeftInput  int `yaml:"leftInput"`
	RightInput int `yaml:"rightInput"`
}

type authConfig struct {
	JwtSecret string `yaml:"jwtSecret"`
}

type fileConfig struct {
	Server   serverConfig   `yaml:"server"`
	Database databaseConfig `yaml:"database"`
	Global   globalConfig   `yaml:"global"`
	Config   configConfig   `yaml:"config"`
	Auth     authConfig     `yaml:"auth"`
}

func init() {
	currentDir, err := os.Getwd()
	if err != nil {
		panic("Failed to obtain the absolute path of the current directory: " + err.Error())
	}

	baseDir := currentDir
	configFilePath := filepath.Join(currentDir, "config", "config.yaml")
	if _, err := os.Stat(configFilePath); os.IsNotExist(err) {
		parentDir := filepath.Dir(currentDir)
		parentConfigPath := filepath.Join(parentDir, "config", "config.yaml")
		if _, err := os.Stat(parentConfigPath); err == nil {
			baseDir = parentDir
			configFilePath = parentConfigPath
		}
	}

	content, err := os.ReadFile(configFilePath)
	if err != nil {
		panic("配置文件读取错误,请检查文件路径: " + err.Error())
	}

	var cfg fileConfig
	if err := yaml.Unmarshal(content, &cfg); err != nil {
		panic("配置文件解析错误,请检查文件内容: " + err.Error())
	}

	BaseDir = baseDir
	AppMode = cfg.Server.AppMode
	HTTPPort = cfg.Server.HTTPPort

	Db = cfg.Database.Db
	DbHost = cfg.Database.DbHost
	DbPort = cfg.Database.DbPort
	DbUser = cfg.Database.DbUser
	DbPass = cfg.Database.DbPassWord
	DbName = cfg.Database.DbName
	SlowThreshold = 200 * time.Millisecond
	if cfg.Database.SlowThreshold != "" {
		if duration, err := time.ParseDuration(cfg.Database.SlowThreshold); err == nil && duration > 0 {
			SlowThreshold = duration
		}
	}
	RedisHost = cfg.Database.RedisHost
	RedisPort = cfg.Database.RedisPort
	JwtSecret = loadJwtSecret(cfg.Auth.JwtSecret)
	UseUUID = cfg.Database.UseUUID
	DbCharset = cfg.Database.DbCharset

	RcsIP = cfg.Global.RcsIP
	RcsPort = cfg.Global.RcsPort
	RcsToken = cfg.Global.RcsToken
	RollerIP = cfg.Global.RollerIP
	RollerPort = cfg.Global.RollerPort
	BufferIP = cfg.Global.BufferIP
	BufferPort = cfg.Global.BufferPort
	LifterIP = cfg.Global.LifterIP
	LifterPort = cfg.Global.LifterPort
	TcsIP = cfg.Global.TcsIP
	TcsPort = cfg.Global.TcsPort
	MiddlewareSystemPort = cfg.Global.MiddlewareSystemPort
	BountyBaseCount = cfg.Global.BountyBaseCount
	PriorityOne = cfg.Global.PriorityOne
	PriorityTwo = cfg.Global.PriorityTwo
	PriorityThree = cfg.Global.PriorityThree
	PriorityBase = cfg.Global.PriorityBase

	Load = cfg.Config.Load
	UnLoad = cfg.Config.UnLoad
	NgUnLoad = cfg.Config.NgUnLoad
	LeftInput = cfg.Config.LeftInput
	RightInput = cfg.Config.RightInput
}

func loadJwtSecret(configSecret string) string {
	if envSecret := strings.TrimSpace(os.Getenv("POD2_JWT_SECRET")); envSecret != "" {
		return envSecret
	}
	return strings.TrimSpace(configSecret)
}
