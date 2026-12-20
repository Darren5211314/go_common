package text

import (
	"encoding/json"
	"html"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	codeDigitsMin     = 4
	codeDigitsMax     = 8
	codeScoreNearGap  = 10 // 最高分与次高分差 ≤ 此值视为冲突
	codeKeywordWindow = 20 // 关键词与数字最大间隔（rune）
)

// SmsCodeCandidate 单个验证码候选及评分详情。
type SmsCodeCandidate struct {
	Code       string  // 候选数字
	Score      int     // 总分
	Rule       string  // 主要命中规则说明
	Start      int     // 在预处理后文本中的字节起点
	End        int     // 字节终点（不含）
	Confidence float64 // 相对置信度 0～1
}

// SmsCodeResult 验证码提取结构化结果。
type SmsCodeResult struct {
	Code       string            // 最终选用的验证码；冲突或未找到为空
	Found      bool              // 是否唯一确定
	Confidence float64           // 最终结果置信度
	Candidates []SmsCodeCandidate // 过滤后参与打分的全部候选（含冲突时）
}

var (
	reDateYMD = regexp.MustCompile(
		`(?:19|20)\d{2}[-/.](?:0?[1-9]|1[0-2])[-/.](?:0?[1-9]|[12]\d|3[01])`,
	)
	reDateCN = regexp.MustCompile(
		`(?:19|20)\d{2}\s*年\s*(?:0?[1-9]|1[0-2])\s*月\s*(?:0?[1-9]|[12]\d|3[01])\s*日?`,
	)
	reDateCompact = regexp.MustCompile(
		`(?:19|20)\d{2}(?:0[1-9]|1[0-2])(?:0[1-9]|[12]\d|3[01])`,
	)
	reTime = regexp.MustCompile(
		`(?:[01]?\d|2[0-3]):[0-5]\d(?::[0-5]\d)?`,
	)
	rePhone = regexp.MustCompile(
		`(?:\+?86[-\s]?)?1[3-9]\d{9}`,
	)
	reUnix10 = regexp.MustCompile(`(?:^|[^\d])(\d{10})(?:[^\d]|$)`)
	reUnix13 = regexp.MustCompile(`(?:^|[^\d])(\d{13})(?:[^\d]|$)`)
	reLongDigits = regexp.MustCompile(`(?:^|[^\d])(\d{9,})(?:[^\d]|$)`)

	codeKeywords = []string{
		"verification code",
		"verify code",
		"验证码为",
		"验证码是",
		"验证码",
		"校验码",
		"动态码",
		"确认码",
		"安全码",
		"授权码",
		"code",
		"OTP",
		"otp",
		"PIN",
		"pin",
	}
)

type byteInterval struct {
	start, end int
}

type rawCandidate struct {
	code  string
	start int
	end   int
}

// getSmsCode 提取验证码数字串；找不到或冲突返回空串。
func getSmsCode(sms string, digits int) string {
	return getSmsCodeDetail(sms, digits).Code
}

// getSmsCodeDetail 提取验证码并返回结构化详情。
func getSmsCodeDetail(sms string, digits int) SmsCodeResult {
	empty := SmsCodeResult{}
	if strings.TrimSpace(sms) == "" || digits < codeDigitsMin || digits > codeDigitsMax {
		return empty
	}

	prepared := preprocessSMS(sms)
	if prepared == "" {
		return empty
	}

	blocked := collectBlockedIntervals(prepared)
	raws := collectDigitCandidates(prepared, digits)
	var kept []rawCandidate
	for _, c := range raws {
		if intervalCovers(blocked, c.start, c.end) {
			continue
		}
		kept = append(kept, c)
	}
	if len(kept) == 0 {
		return empty
	}
	if len(kept) == 1 {
		scored := scoreCandidate(prepared, kept[0], digits)
		scored.Confidence = confidenceFromScore(scored.Score)
		return SmsCodeResult{
			Code:       scored.Code,
			Found:      true,
			Confidence: scored.Confidence,
			Candidates: []SmsCodeCandidate{scored},
		}
	}

	scored := make([]SmsCodeCandidate, 0, len(kept))
	for _, c := range kept {
		item := scoreCandidate(prepared, c, digits)
		item.Confidence = confidenceFromScore(item.Score)
		scored = append(scored, item)
	}
	sortCandidatesByScore(scored)

	best := scored[0]
	conflict := false
	for i := 1; i < len(scored); i++ {
		if best.Score-scored[i].Score <= codeScoreNearGap {
			conflict = true
			break
		}
	}
	if conflict {
		return SmsCodeResult{
			Found:      false,
			Candidates: scored,
		}
	}
	return SmsCodeResult{
		Code:       best.Code,
		Found:      true,
		Confidence: best.Confidence,
		Candidates: scored,
	}
}

func sortCandidatesByScore(scored []SmsCodeCandidate) {
	for i := 0; i < len(scored); i++ {
		for j := i + 1; j < len(scored); j++ {
			if scored[j].Score > scored[i].Score ||
				(scored[j].Score == scored[i].Score && scored[j].Start < scored[i].Start) {
				scored[i], scored[j] = scored[j], scored[i]
			}
		}
	}
}

func confidenceFromScore(score int) float64 {
	const hi = 165.0
	v := float64(score)
	if v <= 0 {
		return 0
	}
	if v >= hi {
		return 1
	}
	return v / hi
}

func preprocessSMS(sms string) string {
	s := html.UnescapeString(sms)
	s = fullWidthDigitsToHalf(s)
	if joined, ok := collectJSONStrings(s); ok {
		s = joined
	}
	s = normalizeSMSSpace(s)
	return strings.TrimSpace(s)
}

func fullWidthDigitsToHalf(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r >= '０' && r <= '９' {
			b.WriteRune(r - '０' + '0')
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func collectJSONStrings(s string) (string, bool) {
	trim := strings.TrimSpace(s)
	if trim == "" {
		return "", false
	}
	first := trim[0]
	if first != '{' && first != '[' {
		return "", false
	}
	var root any
	if err := json.Unmarshal([]byte(trim), &root); err != nil {
		return "", false
	}
	var parts []string
	var walk func(any)
	walk = func(v any) {
		switch t := v.(type) {
		case string:
			if t != "" {
				parts = append(parts, t)
			}
		case []any:
			for _, item := range t {
				walk(item)
			}
		case map[string]any:
			for _, item := range t {
				walk(item)
			}
		}
	}
	walk(root)
	if len(parts) == 0 {
		return "", false
	}
	return strings.Join(parts, " "), true
}

func normalizeSMSSpace(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	prevSpace := false
	for _, r := range s {
		if r == '\r' {
			continue
		}
		if r == '\n' || r == '\t' || r == '\v' || r == '\f' || unicode.IsSpace(r) {
			if !prevSpace {
				b.WriteByte(' ')
				prevSpace = true
			}
			continue
		}
		prevSpace = false
		b.WriteRune(r)
	}
	return b.String()
}

func collectDigitCandidates(s string, digits int) []rawCandidate {
	var out []rawCandidate
	i := 0
	for i < len(s) {
		if s[i] < '0' || s[i] > '9' {
			i++
			continue
		}
		j := i
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j-i == digits {
			out = append(out, rawCandidate{
				code:  s[i:j],
				start: i,
				end:   j,
			})
		}
		i = j
	}
	return out
}

func collectBlockedIntervals(s string) []byteInterval {
	var out []byteInterval
	add := func(start, end int) {
		if start < 0 || end > len(s) || start >= end {
			return
		}
		out = append(out, byteInterval{start: start, end: end})
	}

	for _, re := range []*regexp.Regexp{reDateYMD, reDateCN, reDateCompact} {
		for _, loc := range re.FindAllStringIndex(s, -1) {
			end := loc[1]
			rest := s[end:]
			trimLeft := 0
			for trimLeft < len(rest) && (rest[trimLeft] == ' ' || rest[trimLeft] == 'T' || rest[trimLeft] == 't') {
				trimLeft++
			}
			if m := reTime.FindStringIndex(rest[trimLeft:]); m != nil && m[0] == 0 {
				end = end + trimLeft + m[1]
			}
			add(loc[0], end)
		}
	}
	for _, loc := range reTime.FindAllStringIndex(s, -1) {
		add(loc[0], loc[1])
	}
	for _, loc := range rePhone.FindAllStringIndex(s, -1) {
		add(loc[0], loc[1])
	}
	for _, re := range []*regexp.Regexp{reUnix10, reUnix13, reLongDigits} {
		for _, sub := range re.FindAllStringSubmatchIndex(s, -1) {
			if len(sub) >= 4 {
				add(sub[2], sub[3])
			}
		}
	}
	return mergeIntervals(out)
}

func mergeIntervals(in []byteInterval) []byteInterval {
	if len(in) == 0 {
		return in
	}
	for i := 0; i < len(in); i++ {
		for j := i + 1; j < len(in); j++ {
			if in[j].start < in[i].start {
				in[i], in[j] = in[j], in[i]
			}
		}
	}
	out := []byteInterval{in[0]}
	for i := 1; i < len(in); i++ {
		last := &out[len(out)-1]
		if in[i].start <= last.end {
			if in[i].end > last.end {
				last.end = in[i].end
			}
			continue
		}
		out = append(out, in[i])
	}
	return out
}

func intervalCovers(intervals []byteInterval, start, end int) bool {
	for _, iv := range intervals {
		if start >= iv.start && end <= iv.end {
			return true
		}
	}
	return false
}

func scoreCandidate(text string, c rawCandidate, digits int) SmsCodeCandidate {
	score := 0
	var rules []string

	if len(c.code) == digits {
		score += 20
		rules = append(rules, "len")
	}

	kwHit, kwNear := keywordHit(text, c.start, c.end)
	if kwHit {
		score += 100
		rules = append(rules, "keyword")
		if kwNear {
			score += 20
			rules = append(rules, "keyword_near")
		}
	}

	if separatorBefore(text, c.start) {
		score += 15
		rules = append(rules, "sep_before")
	}

	if runeIndex(text, c.start) < 50 {
		score += 10
		rules = append(rules, "near_head")
	}

	if insideDelimiter(text, c.start, c.end) {
		score += 5
		rules = append(rules, "in_delim")
	}

	if durationNearby(text, c.start, c.end) {
		score -= 40
		rules = append(rules, "duration")
	}

	if isRepeatedDigits(c.code) {
		score -= 20
		rules = append(rules, "repeated")
	}

	return SmsCodeCandidate{
		Code:  c.code,
		Score: score,
		Rule:  strings.Join(rules, "+"),
		Start: c.start,
		End:   c.end,
	}
}

func keywordHit(text string, start, end int) (hit bool, near bool) {
	pre := text[:start]
	preRunes := []rune(pre)
	from := 0
	if len(preRunes) > codeKeywordWindow {
		from = len(preRunes) - codeKeywordWindow
	}
	windowPre := string(preRunes[from:])
	post := text[end:]
	postRunes := []rune(post)
	to := len(postRunes)
	if to > 8 {
		to = 8
	}
	windowPost := string(postRunes[:to])
	windowLower := strings.ToLower(windowPre + windowPost)
	windowPreLower := strings.ToLower(windowPre)

	bestDist := -1
	for _, kw := range codeKeywords {
		k := strings.ToLower(kw)
		if idx := strings.LastIndex(windowPreLower, k); idx >= 0 {
			hit = true
			afterKW := windowPre[idx+len(kw):]
			dist := utf8.RuneCountInString(afterKW)
			if bestDist < 0 || dist < bestDist {
				bestDist = dist
			}
		} else if strings.Contains(windowLower, k) {
			hit = true
		}
	}
	if bestDist >= 0 && bestDist <= 8 {
		near = true
	}
	return hit, near
}

func separatorBefore(text string, start int) bool {
	if start <= 0 {
		return false
	}
	pre := strings.TrimRightFunc(text[:start], unicode.IsSpace)
	if pre == "" {
		return false
	}
	r, _ := utf8.DecodeLastRuneInString(pre)
	switch r {
	case ':', '：', '是', '为', ']', '】', ')', '）', '>', '》', '=':
		return true
	default:
		return false
	}
}

func insideDelimiter(text string, start, end int) bool {
	left := text[:start]
	right := text[end:]
	if strings.ContainsAny(left, "[【(") && strings.ContainsAny(right, "]】)") {
		return true
	}
	if strings.Count(left, "|") >= 1 && strings.Count(right, "|") >= 1 {
		return true
	}
	return false
}

func durationNearby(text string, start, end int) bool {
	pre := []rune(text[:start])
	post := []rune(text[end:])
	preN := 12
	if len(pre) < preN {
		preN = len(pre)
	}
	postN := 12
	if len(post) < postN {
		postN = len(post)
	}
	code := text[start:end]
	ctx := string(pre[len(pre)-preN:]) + code + string(post[:postN])
	ctxLower := strings.ToLower(ctx)

	units := []string{
		"秒钟", "秒", "分钟", "小时", "天内", "天",
		"mins", "min", "seconds", "second", "hours", "hour", "days", "day",
	}
	for _, u := range units {
		u = strings.ToLower(u)
		if strings.Contains(ctxLower, code+u) || strings.Contains(ctxLower, u+code) {
			return true
		}
	}
	if strings.Contains(ctx, "有效期") || strings.Contains(ctx, "内有效") || strings.Contains(ctx, "内输入") {
		for _, u := range []string{"秒", "分", "小时", "天"} {
			if strings.Contains(ctx, u) {
				return true
			}
		}
	}
	return false
}

func isRepeatedDigits(code string) bool {
	if code == "" {
		return false
	}
	for i := 1; i < len(code); i++ {
		if code[i] != code[0] {
			return false
		}
	}
	return true
}

func runeIndex(s string, bytePos int) int {
	if bytePos <= 0 {
		return 0
	}
	if bytePos >= len(s) {
		return utf8.RuneCountInString(s)
	}
	return utf8.RuneCountInString(s[:bytePos])
}
