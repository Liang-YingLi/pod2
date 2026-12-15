package log

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"pod2/pkg/lumberjack"

	"github.com/sirupsen/logrus"
)

var Logger *logrus.Logger

type MyFormatter struct{}

func (m *MyFormatter) Format(entry *logrus.Entry) ([]byte, error) {
	var b *bytes.Buffer
	if entry.Buffer != nil {
		b = entry.Buffer
	} else {
		b = &bytes.Buffer{}
	}

	var newLog string
	timestamp := entry.Time.Format("2006/01/02 - 15:04:05")

	// SetReportCaller(true)即entry.HasCaller()为true
	if entry.HasCaller() && entry.Level >= logrus.InfoLevel {
		newLog = fmt.Sprintf("[%s] %s: %s \n", entry.Level, timestamp, entry.Message)
	} else {
		newLog = fmt.Sprintf("[%s] %s %s:%d: %s \n", entry.Level, timestamp, entry.Caller.File, entry.Caller.Line, entry.Message)
	}

	b.WriteString(newLog)
	return b.Bytes(), nil
}

// TODO 每日生成新日志文件
func init() {
	Logger = logrus.New()

	// 启用Caller(启用文件名、行号记录功能)、输出格式
	Logger.SetReportCaller(true)
	Logger.SetFormatter(&MyFormatter{})

	// 定义日志输入路径
	currentDir, errPath := os.Getwd() // 获取当前目录
	if errPath != nil {
		panic("Failed to obtain the absolute path of the current directory" + errPath.Error())
	}

	var logOutputPath string
	logOutputPath = filepath.Join(currentDir, "log", "logfile") // 定义日志输入路径

	if _, err := os.Stat(logOutputPath); os.IsNotExist(err) {
		parentDir := filepath.Dir(currentDir)                      // 获取上一级目录
		logOutputPath = filepath.Join(parentDir, "log", "logfile") // 定义日志输入路径
	}

	// 修改了一下源码
	// 定义输出路径、日志切分功能
	logger := &lumberjack.Logger{
		//Filename:   fmt.Sprintf("log/logfile/pod2.log"), //所有文件，都是原始那份文件的滚动文件。
		Filename:   filepath.Join(logOutputPath, "pod2.log"), //所有文件，都是原始那份文件的滚动文件。
		MaxSize:    20,                                       // 一个文件最大为 ? M。修改源码后，如果1s内写入日志大小超过？M，那么就会覆盖原来的文件。适当调大该参数就能解决
		MaxBackups: 100,                                      // 保留最近的 ? 个文件。该参数值大于0才生效
		MaxAge:     60,                                       // 保留最近的 ? 天文件。最后被修改的时间开始算。该参数值大于0才生效
		Compress:   false,                                    // 开启后，滚动出来的文件就会被压缩为.gz格式
		LocalTime:  true,
	}

	Logger.SetOutput(io.MultiWriter(logger, os.Stdout))

	_ = logger.Close()
}
