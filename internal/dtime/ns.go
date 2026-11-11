package dtime

// TimeNS 命名空间类型（根包以未导出别名挂到 var Time）。
type TimeNS struct{}

// Now 返回当前时间戳。tenDigits 为 true 返回秒（约 10 位），false 返回毫秒（约 13 位）。
func (TimeNS) Now(tenDigits bool) int64 {
	return nowTimestamp(tenDigits)
}

// FormatUnix 把时间戳格式化为文本，自动识别 10/13 位时间戳；format 用通配符（如 yyyy-mm-dd hh:mm:ss）。
func (TimeNS) FormatUnix(ts int64, format string) string {
	return timestampFormat(ts, format)
}

// ParseUnix 把时间文本解析为时间戳；解析失败返回 0。
// tenDigits 为 true 返回秒，false 返回毫秒。
func (TimeNS) ParseUnix(timeText string, tenDigits bool) int64 {
	return timeToTimestamp(timeText, tenDigits)
}

// Format 自动识别 timeText 的格式并转换为 targetLayout；timeText 为空时使用当前时间。
func (TimeNS) Format(timeText, targetLayout string) string {
	return formatTime(timeText, targetLayout)
}

// Sleep 阻塞当前协程指定毫秒；<=0 立即返回。
func (TimeNS) Sleep(ms int) {
	sleepMs(ms)
}
