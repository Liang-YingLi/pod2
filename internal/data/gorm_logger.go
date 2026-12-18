package data

import (
	"context"
	"errors"
	"strings"
	"time"

	podmetrics "pod2/internal/pkg/metrics"
	"pod2/internal/pkg/requestid"
	podlog "pod2/log"

	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
	gormutils "gorm.io/gorm/utils"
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
		podlog.Logger.Infof(msg, data...)
	}
}

func (l *gormLogger) Warn(_ context.Context, msg string, data ...interface{}) {
	if l.level >= gormlogger.Warn {
		podlog.Logger.Warnf(msg, data...)
	}
}

func (l *gormLogger) Error(_ context.Context, msg string, data ...interface{}) {
	if l.level >= gormlogger.Error {
		podlog.Logger.Errorf(msg, data...)
	}
}

func (l *gormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()

	failed := err != nil && !errors.Is(err, gorm.ErrRecordNotFound)
	slow := l.slowThreshold > 0 && elapsed > l.slowThreshold
	operation := "OTHER"
	if fields := strings.Fields(sql); len(fields) > 0 {
		switch op := strings.ToUpper(fields[0]); op {
		case "SELECT", "INSERT", "UPDATE", "DELETE":
			operation = op
		}
	}
	podmetrics.ObserveDBQuery(operation, elapsed, failed, slow)

	requestID := requestid.FromContext(ctx)
	prefix := func(name string) string {
		if requestID == "" {
			return name
		}
		return name + " request_id=" + requestID
	}
	switch {
	case failed && l.level >= gormlogger.Error:
		podlog.Logger.Errorf("%s | %s | elapsed=%v | rows=%d | sql=%s", prefix("SQL Error"), caller(), elapsed, rows, sql)
	case slow && l.level >= gormlogger.Warn:
		podlog.Logger.Warnf("%s | %s | elapsed=%v | threshold=%v | rows=%d | sql=%s", prefix("Slow SQL"), caller(), elapsed, l.slowThreshold, rows, sql)
	case l.level >= gormlogger.Info:
		podlog.Logger.Infof("%s | %s | elapsed=%v | rows=%d | sql=%s", prefix("SQL"), caller(), elapsed, rows, sql)
	}
}

func caller() string {
	file := gormutils.FileWithLineNum()
	if idx := strings.Index(file, "pod2/"); idx >= 0 {
		return file[idx:]
	}
	return file
}
