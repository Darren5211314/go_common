// Package dlog 基于 zap 的日志：彩色控制台 + 可选文件落盘（按大小轮转），首次使用时自动初始化。
package dlog

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Config 日志配置。
type Config struct {
	Level        string // debug/info/warn/error/dpanic/panic/fatal；空=debug
	Console      bool   // 输出到控制台；未指定文件时强制开启
	ConsoleColor bool   // 控制台彩色输出
	File         string // 日志文件路径；空=不落盘
	MaxSizeMB    int    // 单个文件上限(MB)；<=0 用 100
	MaxBackups   int    // 保留历史文件个数；<0 不清理；0 用 5
	Compress     bool   // 轮转后的历史文件是否 gzip 压缩
	CallerSkip   int    // 在默认跳过 1 层之上的额外栈帧数
}

type logState struct {
	logger *zap.Logger
	sugar  *zap.SugaredLogger
	closer interface{ Close() error }
}

var (
	current   atomic.Pointer[logState]
	initOnce  sync.Once
	configMu  sync.Mutex
	activeCfg = defaultConfig()
)

// 初始化 显式触发初始化（可重复调用，安全）。日常不必调用，首次打日志会自动初始化。
func init() {
	ensureInit()
}

func defaultConfig() Config {
	return Config{
		Level:        "debug",
		Console:      true,
		ConsoleColor: true,
		MaxSizeMB:    100,
		MaxBackups:   5,
	}
}

func ensureInit() {
	initOnce.Do(func() {
		state, err := build(defaultConfig(), 1)
		if err != nil {
			// 默认配置仅控制台输出，正常不会失败
			panic(err)
		}
		current.Store(state)
		zap.ReplaceGlobals(state.logger)
	})
}

// Configure 应用新配置并替换全局日志；失败时保持原配置不变。
func Configure(cfg Config) error {
	initOnce.Do(func() {})
	state, err := build(cfg, 1+cfg.CallerSkip)
	if err != nil {
		return err
	}
	configMu.Lock()
	old := current.Swap(state)
	activeCfg = cfg
	configMu.Unlock()
	zap.ReplaceGlobals(state.logger)
	if old != nil && old.closer != nil {
		_ = old.closer.Close()
	}
	return nil
}

// SetLevel 动态调整日志级别，输出目标保持不变。
func SetLevel(level string) error {
	configMu.Lock()
	cfg := activeCfg
	configMu.Unlock()
	cfg.Level = level
	return Configure(cfg)
}

// SetFile 开启（或关闭，path 为空）文件落盘，其余配置保持不变。
func SetFile(path string) error {
	configMu.Lock()
	cfg := activeCfg
	configMu.Unlock()
	cfg.File = path
	return Configure(cfg)
}

// Sync 刷新缓冲日志到输出目标。
func Sync() error {
	if state := current.Load(); state != nil {
		return state.logger.Sync()
	}
	return nil
}

func parseLevel(level string) (zapcore.Level, error) {
	level = strings.ToLower(strings.TrimSpace(level))
	if level == "" {
		return zapcore.DebugLevel, nil
	}
	var parsed zapcore.Level
	if err := parsed.UnmarshalText([]byte(level)); err != nil {
		return 0, fmt.Errorf("无效日志级别 %q: %w", level, err)
	}
	return parsed, nil
}

func build(cfg Config, callerSkip int) (*logState, error) {
	level, err := parseLevel(cfg.Level)
	if err != nil {
		return nil, err
	}

	encodeCfg := zap.NewDevelopmentEncoderConfig()
	if cfg.ConsoleColor {
		encodeCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
	} else {
		encodeCfg.EncodeLevel = zapcore.CapitalLevelEncoder
	}
	encodeCfg.EncodeTime = func(t time.Time, encoder zapcore.PrimitiveArrayEncoder) {
		encoder.AppendString(t.Format("2006-01-02 15:04:05.000"))
	}
	encodeCfg.EncodeCaller = zapcore.ShortCallerEncoder

	var cores []zapcore.Core
	var closer interface{ Close() error }

	if cfg.Console || cfg.File == "" {
		cores = append(cores, zapcore.NewCore(
			zapcore.NewConsoleEncoder(encodeCfg),
			zapcore.AddSync(os.Stdout),
			level,
		))
	}

	if cfg.File != "" {
		writer, err := newRotateWriter(cfg.File, cfg.MaxSizeMB, cfg.MaxBackups, cfg.Compress)
		if err != nil {
			return nil, err
		}
		closer = writer
		fileCfg := zap.NewProductionEncoderConfig()
		fileCfg.EncodeTime = zapcore.ISO8601TimeEncoder
		fileCfg.EncodeLevel = zapcore.CapitalLevelEncoder
		cores = append(cores, zapcore.NewCore(
			zapcore.NewJSONEncoder(fileCfg),
			zapcore.AddSync(writer),
			level,
		))
	}

	if len(cores) == 0 {
		return nil, errors.New("日志未配置任何输出目标")
	}

	// CallerSkip：跳过 dlog 包装层，行号落在业务调用处。
	logger := zap.New(zapcore.NewTee(cores...), zap.AddCaller(), zap.AddCallerSkip(callerSkip))
	return &logState{logger: logger, sugar: logger.Sugar(), closer: closer}, nil
}

// Sugar 返回当前 SugaredLogger（带 CallerSkip）。
func Sugar() *zap.SugaredLogger {
	ensureInit()
	if state := current.Load(); state != nil {
		return state.sugar
	}
	return zap.NewNop().Sugar()
}
