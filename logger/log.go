// Package aqlog 日志封装
package aqlog

import (
	"context"
	"flag"
	"os"
	"strings"
	"sync"

	"github.com/annie-lv/lynlib/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	logLevel  = flag.String("logging", "info", "日志级别(debug, info, warning, error)")
	logPrefix = flag.String("log_file_prefix", "", "日志文件路径")

	loggerOnce    sync.Once
	mainLogger    *Logger
	defaultLogger *Logger
	logHooks      []Hook
	hookMu        sync.RWMutex
)

// LogFunc 日志函数类型
type LogFunc func(ctx context.Context, name string, fields ...zap.Field)

// Hook 日志钩子
type Hook struct {
	// Debug 调试日志钩子
	Debug LogFunc
	// Info 信息日志钩子
	Info LogFunc
	// Warn 警告日志钩子
	Warn LogFunc
	// Error 错误日志钩子
	Error LogFunc
	// Fatal 致命错误日志钩子
	Fatal LogFunc
}

// AddHook 添加日志钩子（线程安全）
func AddHook(hook Hook) {
	hookMu.Lock()
	defer hookMu.Unlock()
	logHooks = append(logHooks, hook)
}

// ClearHooks 清空所有日志钩子
func ClearHooks() {
	hookMu.Lock()
	defer hookMu.Unlock()
	logHooks = logHooks[:0]
}

// getHooks 获取日志钩子副本（线程安全）
func getHooks() []Hook {
	hookMu.RLock()
	defer hookMu.RUnlock()
	hooks := make([]Hook, len(logHooks))
	copy(hooks, logHooks)
	return hooks
}

// Debug 记录调试日志
func Debug(ctx context.Context, name string, fields ...zap.Field) {
	hooks := getHooks()
	for _, hook := range hooks {
		if hook.Debug != nil {
			hook.Debug(ctx, name, fields...)
		}
	}
	getDefaultLog().Debug(name, fields...)
}

// Info 记录信息日志
func Info(ctx context.Context, name string, fields ...zap.Field) {
	hooks := getHooks()
	for _, hook := range hooks {
		if hook.Info != nil {
			hook.Info(ctx, name, fields...)
		}
	}
	getDefaultLog().Info(name, fields...)
}

// Warn 记录警告日志
func Warn(ctx context.Context, name string, fields ...zap.Field) {
	hooks := getHooks()
	for _, hook := range hooks {
		if hook.Warn != nil {
			hook.Warn(ctx, name, fields...)
		}
	}
	getDefaultLog().Warn(name, fields...)
}

// Error 记录错误日志
func Error(ctx context.Context, name string, fields ...zap.Field) {
	hooks := getHooks()
	for _, hook := range hooks {
		if hook.Error != nil {
			hook.Error(ctx, name, fields...)
		}
	}
	getDefaultLog().Error(name, fields...)
}

// Fatal 记录致命错误日志（会终止程序）
func Fatal(ctx context.Context, name string, fields ...zap.Field) {
	hooks := getHooks()
	for _, hook := range hooks {
		if hook.Fatal != nil {
			hook.Fatal(ctx, name, fields...)
		}
	}
	getDefaultLog().Fatal(name, fields...)
}

// InitLogger 初始化项目日志
func InitLogger(serviceName string) *Logger {
	loggerOnce.Do(func() {
		initLogger(*logLevel, *logPrefix, serviceName)
	})
	return mainLogger
}

var logOnce sync.Once

// getDefaultLog 获取默认日志实例
func getDefaultLog() *Logger {
	if mainLogger != nil {
		return mainLogger
	}
	if defaultLogger == nil {
		logOnce.Do(func() {
			logger, _ := zap.NewProduction(zap.AddCallerSkip(1))
			defaultLogger = &Logger{Logger: logger}
		})
	}
	return defaultLogger
}

// Logger 日志处理器
type Logger struct {
	*zap.Logger
}

// Debug 记录调试日志
func (l *Logger) Debug(msg string, fields ...zap.Field) {
	l.Logger.Debug(msg, fields...)
}

// Info 记录信息日志
func (l *Logger) Info(msg string, fields ...zap.Field) {
	l.Logger.Info(msg, fields...)
}

// Warn 记录警告日志
func (l *Logger) Warn(msg string, fields ...zap.Field) {
	l.Logger.Warn(msg, fields...)
}

// Error 记录错误日志
func (l *Logger) Error(msg string, fields ...zap.Field) {
	l.Logger.Error(msg, fields...)
}

// Fatal 记录致命错误日志（会终止程序）
func (l *Logger) Fatal(msg string, fields ...zap.Field) {
	l.Logger.Fatal(msg, fields...)
}

// Sync 同步日志缓冲区
func (l *Logger) Sync() error {
	return l.Logger.Sync()
}

// With 创建带字段的日志实例
func (l *Logger) With(fields ...zap.Field) *Logger {
	return &Logger{Logger: l.Logger.With(fields...)}
}

// Named 创建带名称的日志实例
func (l *Logger) Named(name string) *Logger {
	return &Logger{Logger: l.Logger.Named(name)}
}

// 日志级别映射
var logLevelMap = map[string]zapcore.Level{
	"debug":   zapcore.DebugLevel,
	"info":    zapcore.InfoLevel,
	"warning": zapcore.WarnLevel,
	"warn":    zapcore.WarnLevel,
	"error":   zapcore.ErrorLevel,
	"fatal":   zapcore.FatalLevel,
}

// initLogger 初始化日志器
func initLogger(logLevelStr string, logFilePath string, serviceName string) {
	if logFilePath == "" {
		return
	}
	level, ok := logLevelMap[logLevelStr]
	if !ok {
		level = zapcore.InfoLevel
	}
	mainLogger = NewLogger(logFilePath, level, 100, 50, 30, false, serviceName)
}

// LoggerConfig 日志配置
type LoggerConfig struct {
	FilePath    string
	Level       zapcore.Level
	MaxSize     int // 单位：MB
	MaxBackups  int
	MaxAge      int // 单位：天
	Compress    bool
	ServiceName string
	Development bool
	AddCaller   bool
}

// NewLogger 创建日志实例
// filePath 日志文件路径
// level 日志级别
// maxSize 每个日志文件保存的最大尺寸 单位：M
// maxBackups 日志文件最多保存多少个备份
// maxAge 文件最多保存多少天
// compress 是否压缩
// serviceName 服务名
func NewLogger(filePath string, level zapcore.Level, maxSize int, maxBackups int, maxAge int, compress bool, serviceName string) *Logger {
	return NewLoggerWithConfig(LoggerConfig{
		FilePath:    filePath,
		Level:       level,
		MaxSize:     maxSize,
		MaxBackups:  maxBackups,
		MaxAge:      maxAge,
		Compress:    compress,
		ServiceName: serviceName,
		Development: false,
		AddCaller:   true,
	})
}

// NewLoggerWithConfig 使用配置创建日志实例
func NewLoggerWithConfig(config LoggerConfig) *Logger {
	core := newCore(config)
	opts := []zap.Option{
		zap.Fields(zap.String("serviceName", config.ServiceName)),
		zap.AddCallerSkip(1),
	}

	if config.AddCaller {
		opts = append(opts, zap.AddCaller())
	}

	if config.Development {
		opts = append(opts, zap.Development())
	}

	opts = append(opts, zap.OnFatal(zapcore.CheckWriteAction(uint8(255))))

	innerLogger := zap.New(core, opts...)
	return &Logger{Logger: innerLogger}
}

// newCore 创建 zapcore.Core
func newCore(config LoggerConfig) zapcore.Core {
	// 日志文件配置
	hook := lumberjack.Logger{
		Filename:   config.FilePath,
		MaxSize:    config.MaxSize,
		MaxBackups: config.MaxBackups,
		MaxAge:     config.MaxAge,
		Compress:   config.Compress,
		LocalTime:  true,
	}

	// 设置日志级别
	atomicLevel := zap.NewAtomicLevel()
	atomicLevel.SetLevel(config.Level)

	// 编码器配置
	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
		EncodeName:     zapcore.FullNameEncoder,
	}

	// 开发模式使用更友好的编码器
	var encoder zapcore.Encoder
	if config.Development {
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	} else {
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	}

	// 同时输出到文件和控制台
	writeSyncer := zapcore.NewMultiWriteSyncer(
		zapcore.AddSync(&hook),
		zapcore.AddSync(os.Stdout),
	)

	return zapcore.NewCore(encoder, writeSyncer, atomicLevel)
}

// Sync 同步所有日志缓冲区
func Sync() error {
	if mainLogger != nil {
		if err := mainLogger.Sync(); err != nil {
			return err
		}
	}
	if defaultLogger != nil {
		return defaultLogger.Sync()
	}
	return nil
}

// GetLogger 获取主日志实例
func GetLogger() *Logger {
	if mainLogger != nil {
		return mainLogger
	}
	return getDefaultLog()
}

// InitLoggerFromYAML 从 YAML 配置初始化 logger。
// 配置路径：
//   - server.name: 服务名称
//   - log.level: 日志级别
//   - log.file.filename: 日志文件名
//
// 如果配置不存在，使用默认值。
func InitLoggerFromYAML(reader config.YAMLConfigReader, defaultServiceName string) *Logger {
	serviceName := defaultServiceName
	if reader != nil {
		if name, err := reader.ReadString("server", "name"); err == nil && strings.TrimSpace(name) != "" {
			serviceName = strings.TrimSpace(name)
		}
	}

	if reader != nil {
		if logLevel, err := reader.ReadString("log", "level"); err == nil && strings.TrimSpace(logLevel) != "" {
			_ = flag.Set("logging", strings.TrimSpace(logLevel))
		}
		if filename, err := reader.ReadString("log", "file", "filename"); err == nil && strings.TrimSpace(filename) != "" {
			_ = flag.Set("log_file_prefix", strings.TrimSpace(filename))
		}
	}

	InitLogger(serviceName)
	return GetLogger().Named("main")
}
