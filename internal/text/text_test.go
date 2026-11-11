package text

import "testing"

func TestLeftRightMidUnicode(t *testing.T) {
	const content = "你好世界abc"

	if got := left(content, 2); got != "你好" {
		t.Fatalf("left(2)=%q", got)
	}
	if got := left(content, 0); got != "" {
		t.Fatalf("left(0)=%q", got)
	}
	if got := left(content, 100); got != content {
		t.Fatalf("left(100)=%q", got)
	}
	if got := right(content, 3); got != "abc" {
		t.Fatalf("right(3)=%q", got)
	}
	if got := right(content, 6); got != "好世界abc" {
		t.Fatalf("right(6)=%q", got)
	}
	if got := mid(content, 3, 2); got != "世界" {
		t.Fatalf("mid(3,2)=%q", got)
	}
	if got := mid(content, 5, 100); got != "abc" {
		t.Fatalf("mid(5,100)=%q", got)
	}
	if got := mid(content, 99, 2); got != "" {
		t.Fatalf("mid(99,2)=%q", got)
	}
}

func TestLenAndFind(t *testing.T) {
	if got := textLen("你好abc"); got != 5 {
		t.Fatalf("Len=%d", got)
	}
	if got := findText("你好世界", "世界"); got != 3 {
		t.Fatalf("Find=%d", got)
	}
	if got := findText("你好", ""); got != 0 {
		t.Fatalf("Find empty=%d", got)
	}
	if got := findText("你好", "x"); got != 0 {
		t.Fatalf("Find missing=%d", got)
	}
}
