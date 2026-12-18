package data

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	podmetrics "pod2/internal/pkg/metrics"
	"pod2/internal/pkg/requestid"
	podlog "pod2/log"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type gormLogger struct {
	level         gormlogger.LogLevel
	slowThreshold time.Duration
}

func newGormLogger(level gormlogger.LogLevel, slowThreshold time.Duration) *gormLogger {
	return &gormLogger{
		level:         level,
		slowThreshold: slowThreshold,
	}
}

func (l *gormLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	cloned := *l
	cloned.level = level
	return &cloned
}

func (l *gormLogger) Info(_ context.Context, msg string, data ...interface{}) {
	if l.level >= gormlogger.Info {
		gormLog().Debugf(msg, data...)
	}
}

func (l *gormLogger) Warn(_ context.Context, msg string, data ...interface{}) {
	if l.level >= gormlogger.Warn {
		gormLog().Warnf(msg, data...)
	}
}

func (l *gormLogger) Error(_ context.Context, msg string, data ...interface{}) {
	if l.level >= gormlogger.Error {
		gormLog().Errorf(msg, data...)
	}
}

func (l *gormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()
	operation := podmetrics.SQLOperation(sql)
	notFound := errors.Is(err, gorm.ErrRecordNotFound)

	result := "ok"
	if err != nil && !notFound {
		result = "error"
	}
	slow := l.slowThreshold > 0 && elapsed > l.slowThreshold
	podmetrics.ObserveDBQuery(operation, elapsed, result, slow)

	if l.level <= gormlogger.Silent {
		return
	}

	switch {
	case err != nil && !notFound && l.level >= gormlogger.Error:
		gormLog().Errorf("%s | %s | elapsed=%v | rows=%d | sql=%s", logPrefix("SQL Error", ctx), caller(), elapsed, rows, sql)
	case slow && l.level >= gormlogger.Warn:
		gormLog().Warnf("%s | %s | elapsed=%v | threshold=%v | rows=%d | sql=%s", logPrefix("Slow SQL", ctx), caller(), elapsed, l.slowThreshold, rows, sql)
	case l.level >= gormlogger.Info:
		gormLog().Debugf("%s | %s | elapsed=%v | rows=%d | sql=%s", logPrefix("SQL", ctx), caller(), elapsed, rows, sql)
	}
}

func logPrefix(name string, ctx context.Context) string {
	if id := requestid.FromContext(ctx); id != "" {
		return name + " request_id=" + id
	}
	return name
}

func gormLog() *logrus.Logger {
	if podlog.Logger != nil {
		return podlog.Logger
	}
	return logrus.StandardLogger()
}

func caller() string {
	for i := 2; i < 15; i++ {
		_, file, line, ok := runtime.Caller(i)
		if !ok {
			break
		}
		file = filepath.ToSlash(file)
		if strings.Contains(file, "gorm.io/") || strings.HasSuffix(file, "internal/data/gorm_logger.go") {
			continue
		}
		if idx := strings.Index(file, "pod2/"); idx >= 0 {
			file = file[idx:]
		}
		return fmt.Sprintf("%s:%d", file, line)
	}
	return "unknown"
}
