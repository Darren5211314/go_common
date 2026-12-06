package djson

import (
	"errors"
	"testing"
)

func TestGetSetters(t *testing.T) {
	const text = `{"a":{"b":[1,2,3],"c":"hi"},"n":3.5,"ok":true}`

	if !isValidJSON(text) {
		t.Fatal("valid json rejected")
	}
	if isValidJSON("{") {
		t.Fatal("invalid json accepted")
	}
	if isValidJSON(`{"a":1}xxx`) {
		t.Fatal("trailing junk should be invalid")
	}
	if isValidJSON(`[1]0`) {
		t.Fatal("trailing value should be invalid")
	}
	if !isValidJSON(`{"a":1}  `) {
		t.Fatal("trailing whitespace should remain valid")
	}
	if got := getText(text, "a.c"); got != "hi" {
		t.Fatalf("GetString=%q", got)
	}
	if got := getInt(text, "a.b.1"); got != 2 {
		t.Fatalf("GetInt=%d", got)
	}
	if got := getFloat(text, "n"); got != 3.5 {
		t.Fatalf("GetFloat=%v", got)
	}
	if got := getBool(text, "ok"); !got {
		t.Fatal("GetBool=false")
	}
	if got := memberCount(text, "a.b"); got != 3 {
		t.Fatalf("Count=%d", got)
	}

	out, err := setText(text, "a.c", "bye")
	if err != nil {
		t.Fatal(err)
	}
	if got := getText(out, "a.c"); got != "bye" {
		t.Fatalf("after set=%q", got)
	}

	out, err = setInt(text, "a.b.1", 9)
	if err != nil {
		t.Fatal(err)
	}
	if got := getInt(out, "a.b.1"); got != 9 {
		t.Fatalf("array set=%d", got)
	}

	if _, err = setJSON(text, "a.c", "{"); !errors.Is(err, ErrInvalidJSON) {
		t.Fatalf("want ErrInvalidJSON, got %v", err)
	}

	empty, err := setText("", "x.y", "v")
	if err != nil {
		t.Fatal(err)
	}
	if got := getText(empty, "x.y"); got != "v" {
		t.Fatalf("build from empty=%q", got)
	}
}

func TestDocument(t *testing.T) {
	doc, err := Parse(`{"user":{"name":"alice","age":30}}`)
	if err != nil {
		t.Fatal(err)
	}
	if got := doc.GetString("user.name"); got != "alice" {
		t.Fatalf("name=%q", got)
	}
	if got := doc.GetInt("user.age"); got != 30 {
		t.Fatalf("age=%d", got)
	}
	if err := doc.SetString("user.name", "bob"); err != nil {
		t.Fatal(err)
	}
	if got := doc.GetString("user.name"); got != "bob" {
		t.Fatalf("after set=%q", got)
	}

	reparsed, err := Parse(doc.JSON())
	if err != nil {
		t.Fatalf("reparse: %v", err)
	}
	if got := reparsed.GetString("user.name"); got != "bob" {
		t.Fatalf("reparsed=%q", got)
	}

	if _, err := Parse("{"); !errors.Is(err, ErrInvalidJSON) {
		t.Fatalf("want ErrInvalidJSON, got %v", err)
	}

	built := NewDocument()
	if err := built.SetInt("count", 2); err != nil {
		t.Fatal(err)
	}
	if got := built.GetInt("count"); got != 2 {
		t.Fatalf("built=%d", got)
	}
}
