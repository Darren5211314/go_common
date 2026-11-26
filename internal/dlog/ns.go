package dlog

// LogNS 日志命名空间：级别输出与配置。
type LogNS struct{}

// Debug 输出 Debug 日志（消息 + 交替键值对）。
func (LogNS) Debug(msg string, kv ...any) {
	Sugar().Debugw(msg, kv...)
}

// Info 输出 Info 日志（消息 + 交替键值对）。
func (LogNS) Info(msg string, kv ...any) {
	Sugar().Infow(msg, kv...)
}

// Warn 输出 Warn 日志（消息 + 交替键值对）。
func (LogNS) Warn(msg string, kv ...any) {
	Sugar().Warnw(msg, kv...)
}

// Error 输出 Error 日志（消息 + 交替键值对）。
func (LogNS) Error(msg string, kv ...any) {
	Sugar().Errorw(msg, kv...)
}

// DPanic 输出 DPanic 日志（开发环境随后 panic；生产等同 Error）。
func (LogNS) DPanic(msg string, kv ...any) {
	Sugar().DPanicw(msg, kv...)
}

// Panic 输出 Panic 日志后 panic。
func (LogNS) Panic(msg string, kv ...any) {
	Sugar().Panicw(msg, kv...)
}

// Fatal 输出 Fatal 日志后 os.Exit(1)。
func (LogNS) Fatal(msg string, kv ...any) {
	Sugar().Fatalw(msg, kv...)
}

// Debugf 以 printf 风格输出 Debug。
func (LogNS) Debugf(format string, args ...any) {
	Sugar().Debugf(format, args...)
}

// Infof 以 printf 风格输出 Info。
func (LogNS) Infof(format string, args ...any) {
	Sugar().Infof(format, args...)
}

// Warnf 以 printf 风格输出 Warn。
func (LogNS) Warnf(format string, args ...any) {
	Sugar().Warnf(format, args...)
}

// Errorf 以 printf 风格输出 Error。
func (LogNS) Errorf(format string, args ...any) {
	Sugar().Errorf(format, args...)
}

// DPanicf 以 printf 风格输出 DPanic。
func (LogNS) DPanicf(format string, args ...any) {
	Sugar().DPanicf(format, args...)
}

// Panicf 以 printf 风格输出 Panic 后 panic。
func (LogNS) Panicf(format string, args ...any) {
	Sugar().Panicf(format, args...)
}

// Fatalf 以 printf 风格输出 Fatal 后 os.Exit(1)。
func (LogNS) Fatalf(format string, args ...any) {
	Sugar().Fatalf(format, args...)
}

// Configure 应用日志配置；失败时保持原配置不变。
func (LogNS) Configure(cfg Config) error {
	return Configure(cfg)
}

// SetLevel 动态调整日志级别（debug/info/warn/error）。
func (LogNS) SetLevel(level string) error {
	return SetLevel(level)
}

// SetFile 开启日志文件落盘；path 为空则关闭文件输出。
func (LogNS) SetFile(path string) error {
	return SetFile(path)
}

// Sync 刷新日志缓冲到输出目标。
func (LogNS) Sync() error {
	return Sync()
}
