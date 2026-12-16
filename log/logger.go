package log

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/sirupsen/logrus"

	"pod2/utils"
)

var (
	Logger    *logrus.Logger
	WebLogger *logrus.Logger
)

type myFormatter struct{}

func (m *myFormatter) Format(entry *logrus.Entry) ([]byte, error) {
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

type errRotateFileHook struct {
	writer    io.Writer
	formatter logrus.Formatter
}

func (hook *errRotateFileHook) Levels() []logrus.Level {
	return []logrus.Level{
		logrus.ErrorLevel,
		logrus.PanicLevel,
		logrus.FatalLevel,
	}
}

func (hook *errRotateFileHook) Fire(entry *logrus.Entry) error {
	serialized, err := hook.formatter.Format(entry)
	if err != nil {
		return fmt.Errorf("failed to format entry: %w", err)
	}

	if _, err := hook.writer.Write(serialized); err != nil {
		return fmt.Errorf("failed to write to error log file: %w", err)
	}
	return nil
}

func logSet(finalDirectory string) *logrus.Logger {
	logrusLog := logrus.New()
	logrusLog.SetReportCaller(true)
	logrusLog.SetFormatter(&myFormatter{})
	logrusLog.SetLevel(logrus.DebugLevel)
	if strings.EqualFold(utils.AppMode, "release") {
		logrusLog.SetLevel(logrus.InfoLevel)
	}

	logOutputPath := filepath.Join(utils.BaseDir, "log", finalDirectory)
	if err := os.MkdirAll(logOutputPath, 0755); err != nil {
		panic("Failed to create log directory: " + logOutputPath + err.Error())
	}

	errWriter, err := rotatelogs.New(
		filepath.Join(logOutputPath, "%Y-%m-%d", "pod2_log_err.%Y-%m-%d_%H.log"),
		rotatelogs.WithRotationTime(time.Hour),
		rotatelogs.WithMaxAge(30*24*time.Hour),
	)
	if err != nil {
		panic("Failed to create error log writer: " + err.Error())
	}
	logrusLog.AddHook(&errRotateFileHook{writer: errWriter, formatter: &myFormatter{}})

	writer, err := rotatelogs.New(
		filepath.Join(logOutputPath, "%Y-%m-%d", "pod2_log.%Y-%m-%d_%H.log"),
		rotatelogs.WithRotationTime(time.Hour),
		rotatelogs.WithMaxAge(30*24*time.Hour),
	)
	if err != nil {
		panic("Failed to create log writer: " + err.Error())
	}
	logrusLog.SetOutput(io.MultiWriter(os.Stdout, writer))

	return logrusLog
}

func InitLog() {
	Logger = logSet("logfile")
	WebLogger = logSet("logfile_web")
}
