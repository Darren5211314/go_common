package text

import (
	"strings"
	"testing"
)

func TestGetSmsCodeTencent(t *testing.T) {
	sms := "[Tencent]136260 腾讯视频验证码。有效期60秒，请勿向任何人泄露。如非本人操作，请忽略本短信。"
	if got := getSmsCode(sms, 6); got != "136260" {
		t.Fatalf("got %q", got)
	}
}

func TestGetSmsCodeHTMLEntity(t *testing.T) {
	sms := "&#91;Tencent&#93;136260 腾讯视频验证码。有效期60秒。"
	if got := getSmsCode(sms, 6); got != "136260" {
		t.Fatalf("got %q", got)
	}
}

func TestGetSmsCodePipeFormat(t *testing.T) {
	sms := "yes|[Tencent]731917 腾讯视频验证码。有效期60秒，请勿向任何人泄露。如非本人操作，请忽略本短信。|(腾讯视频 云视听极光)"
	if got := getSmsCode(sms, 6); got != "731917" {
		t.Fatalf("got %q", got)
	}
}

func TestGetSmsCodeJSONWithDates(t *testing.T) {
	sms := `{"code":1,"msg":"ok","data":{"code":"[Tencent]136260 腾讯视频验证码。有效期60秒，请勿向任何人泄露。如非本人操作，请忽略本短信。","code_time":"2026-12-21 03:21:43","expired_date":"2027-03-13 00:00:00"}}`
	if got := getSmsCode(sms, 6); got != "136260" {
		t.Fatalf("got %q", got)
	}
}

func TestGetSmsCodeWithDateTime(t *testing.T) {
	sms := "您的验证码是482913，请在2026-12-21 03:21:43前使用"
	if got := getSmsCode(sms, 6); got != "482913" {
		t.Fatalf("got %q", got)
	}
}

func TestGetSmsCodeFourDigitYearLike(t *testing.T) {
	if got := getSmsCode("您的验证码是1987，请尽快输入", 4); got != "1987" {
		t.Fatalf("1987 got %q", got)
	}
	if got := getSmsCode("您的验证码是2024，请尽快输入", 4); got != "2024" {
		t.Fatalf("2024 got %q", got)
	}
}

func TestGetSmsCodeNextToDate(t *testing.T) {
	sms := "验证码2024，请于2026-12-21前使用"
	if got := getSmsCode(sms, 4); got != "2024" {
		t.Fatalf("got %q", got)
	}
}

func TestGetSmsCodeDurationNoise(t *testing.T) {
	cases := []struct {
		sms  string
		want string
	}{
		{"【平台】验证码846291，有效期60秒", "846291"},
		{"验证码846291，60秒内有效", "846291"},
		{"您的验证码是846291，请在5分钟内输入", "846291"},
	}
	for _, c := range cases {
		if got := getSmsCode(c.sms, 6); got != c.want {
			t.Fatalf("sms=%q got %q want %q", c.sms, got, c.want)
		}
	}
}

func TestGetSmsCodePhoneTimestampOrder(t *testing.T) {
	sms := "手机13812345678，订单号9876543210123，时间戳1700000000与1700000000000，验证码559901有效"
	if got := getSmsCode(sms, 6); got != "559901" {
		t.Fatalf("got %q", got)
	}
}

func TestGetSmsCodeFullWidthDigits(t *testing.T) {
	sms := "验证码是１２３４５６，请尽快输入"
	if got := getSmsCode(sms, 6); got != "123456" {
		t.Fatalf("got %q", got)
	}
}

func TestGetSmsCodeKeywordNewlineSpaces(t *testing.T) {
	sms := "您的验证码是\n\n  778812 ，请勿泄露"
	if got := getSmsCode(sms, 6); got != "778812" {
		t.Fatalf("got %q", got)
	}
}

func TestGetSmsCodeMultipleConflict(t *testing.T) {
	sms := "验证码111111；另一条验证码222222"
	got := getSmsCodeDetail(sms, 6)
	if got.Found || got.Code != "" {
		t.Fatalf("expected conflict empty, got %+v", got)
	}
	if len(got.Candidates) < 2 {
		t.Fatalf("expected >=2 candidates, got %d", len(got.Candidates))
	}
}

func TestGetSmsCodeMultiplePreferKeywordNear(t *testing.T) {
	// 111222 无关键词且靠后；334455 紧跟验证码 → 应明确胜出
	sms := "随机数111222。您的验证码是334455，请尽快输入。"
	if got := getSmsCode(sms, 6); got != "334455" {
		t.Fatalf("got %q detail=%+v", got, getSmsCodeDetail(sms, 6))
	}
}

func TestGetSmsCodeInvalidArgs(t *testing.T) {
	sms := "[Tencent]136260 腾讯视频验证码。"
	if got := getSmsCode("", 6); got != "" {
		t.Fatalf("empty sms: %q", got)
	}
	if got := getSmsCode(sms, 0); got != "" {
		t.Fatalf("digits=0: %q", got)
	}
	if got := getSmsCode(sms, -1); got != "" {
		t.Fatalf("digits=-1: %q", got)
	}
	if got := getSmsCode(sms, 99); got != "" {
		t.Fatalf("digits=99: %q", got)
	}
}

func TestGetSmsCodeOnlyDateTime(t *testing.T) {
	sms := "记录时间 2026-12-21 03:21:43，过期 2027-03-13 00:00:00，戳 1700000000000"
	if got := getSmsCode(sms, 6); got != "" {
		t.Fatalf("got %q", got)
	}
	if got := getSmsCode(sms, 4); got != "" {
		t.Fatalf("4-digit got %q", got)
	}
}

func TestGetSmsCodeDetailSingle(t *testing.T) {
	sms := "[Tencent]136260 腾讯视频验证码。"
	got := getSmsCodeDetail(sms, 6)
	if !got.Found || got.Code != "136260" {
		t.Fatalf("got %+v", got)
	}
	if len(got.Candidates) != 1 || got.Candidates[0].Code != "136260" {
		t.Fatalf("candidates %+v", got.Candidates)
	}
	if got.Confidence <= 0 {
		t.Fatalf("confidence=%v", got.Confidence)
	}
}

func TestTextNSGetSmsCode(t *testing.T) {
	var ns TextNS
	sms := "验证码是654321"
	if got := ns.GetSmsCode(sms, 6); got != "654321" {
		t.Fatalf("got %q", got)
	}
	detail := ns.GetSmsCodeDetail(sms, 6)
	if !detail.Found || detail.Code != "654321" {
		t.Fatalf("detail %+v", detail)
	}
}

func TestGetSmsCodeDoesNotCutPhone(t *testing.T) {
	sms := "请勿将13812345678告知他人，验证码是445566"
	got := getSmsCode(sms, 6)
	if got != "445566" {
		t.Fatalf("got %q", got)
	}
	if strings.Contains(got, "138") {
		t.Fatal("should not cut phone")
	}
}
