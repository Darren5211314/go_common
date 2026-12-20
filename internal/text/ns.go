package text

// TextNS 命名空间类型（根包以未导出别名挂到 var Text）。
// 所有方法按 UTF-8 字符（rune）处理，不按字节切分。
type TextNS struct{}

// LeftOf 返回 flag 第一次出现之前的内容；找不到 flag 时返回空串。
func (TextNS) LeftOf(content, flag string) string {
	return leftText(content, flag)
}

// RightOf 返回 flag 第一次出现之后的内容；找不到 flag 时返回空串。
func (TextNS) RightOf(content, flag string) string {
	return rightText(content, flag)
}

// Left 返回左侧 n 个字符；n<=0 或超出长度时返回空串或整体。
func (TextNS) Left(content string, n int) string {
	return left(content, n)
}

// Right 返回右侧 n 个字符；n<=0 或超出长度时返回空串或整体。
func (TextNS) Right(content string, n int) string {
	return right(content, n)
}

// Len 返回字符（rune）数量，中文按 1 个字符计算。
func (TextNS) Len(content string) int {
	return textLen(content)
}

// Find 返回 sub 第一次出现的位置（从 1 起算）；找不到返回 0。
func (TextNS) Find(content, sub string) int {
	return findText(content, sub)
}

// TrimLeft 去掉左侧空白字符。
func (TextNS) TrimLeft(content string) string {
	return trimLeftSpace(content)
}

// TrimRight 去掉右侧空白字符。
func (TextNS) TrimRight(content string) string {
	return trimRightSpace(content)
}

// Trim 去掉两端空白字符。
func (TextNS) Trim(content string) string {
	return trimSpace(content)
}

// RemoveSpace 去掉全部空白字符（含空格、制表符、换行）。
func (TextNS) RemoveSpace(content string) string {
	return trimAllSpace(content)
}

// Replace 将 rawText 全部替换为 newText；rawText 为空时原样返回。
func (TextNS) Replace(content, rawText, newText string) string {
	return replaceSub(content, rawText, newText)
}

// Mid 从 startPos（从 1 起算）取 n 个字符；越界时截断，非法参数返回空串。
func (TextNS) Mid(content string, startPos, n int) string {
	return mid(content, startPos, n)
}

// Between 返回 leftStr 与 rightStr 之间的内容；任一侧缺失返回空串。
func (TextNS) Between(content, leftStr, rightStr string) string {
	return midText(content, leftStr, rightStr)
}

// IsLetter 判断是否全部为 ASCII 字母；空串返回 false。
func (TextNS) IsLetter(content string) bool {
	return isLetter(content)
}

// IsDigit 判断是否全部为 ASCII 数字；空串返回 false。
func (TextNS) IsDigit(content string) bool {
	return isDigit(content)
}

// IsHan 判断是否全部为汉字；空串返回 false。
func (TextNS) IsHan(content string) bool {
	return isHan(content)
}

// OnlyLetters 只保留 ASCII 字母，其余字符丢弃。
func (TextNS) OnlyLetters(content string) string {
	return lettersOnly(content)
}

// OnlyDigits 只保留 ASCII 数字，其余字符丢弃。
func (TextNS) OnlyDigits(content string) string {
	return digitsOnly(content)
}

// OnlyHan 只保留汉字，其余字符丢弃。
func (TextNS) OnlyHan(content string) string {
	return hanOnly(content)
}

// Random 生成指定长度的随机字符串。
// bits 为字符个数；三个字符集开关全为 false 时默认使用「小写字母 + 数字」。
func (TextNS) Random(bits int, lowerLetters, upperLetters, digit bool) string {
	return randomChars(bits, lowerLetters, upperLetters, digit)
}

// RandomFrom 按自定义字符集生成长度为 n 的随机串；charset 空或 n<=0 返回空串。
func (TextNS) RandomFrom(charset string, n int) string {
	return randomFromCharset(charset, n)
}

// GetSmsCode 从短信全文提取指定完整位数的数字验证码；找不到或候选冲突返回空串。
// digits 为完整位数（4～8），不是尾号。
func (TextNS) GetSmsCode(sms string, digits int) string {
	return getSmsCode(sms, digits)
}

// GetSmsCodeDetail 同 GetSmsCode，并返回候选列表与置信度等结构化详情。
func (TextNS) GetSmsCodeDetail(sms string, digits int) SmsCodeResult {
	return getSmsCodeDetail(sms, digits)
}
