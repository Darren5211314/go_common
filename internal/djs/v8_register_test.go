package djs

import (
	"errors"
	"strings"
	"testing"
)

type fakeV8 struct{}

func (fakeV8) Eval(code string) (string, error) { return "v8:" + code, nil }
func (fakeV8) SetVar(string, any) error         { return nil }
func (fakeV8) GetRaw(string) (any, bool, error) { return nil, false, nil }
func (fakeV8) Interrupt() bool                  { return false }
func (fakeV8) ClearInterrupt()                  {}
func (fakeV8) Close()                           {}

func TestNewV8WithoutRegister(t *testing.T) {
	RegisterV8(nil)
	defer RegisterV8(nil)

	_, err := newV8()
	if err == nil || !strings.Contains(err.Error(), "jsv8") {
		t.Fatalf("want jsv8 hint, got %v", err)
	}
}

func TestNewV8WithRegister(t *testing.T) {
	RegisterV8(func() (V8Backend, error) { return fakeV8{}, nil })
	defer RegisterV8(nil)

	engine, err := newEngine("v8")
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()
	got, err := engine.Eval("1+1")
	if err != nil {
		t.Fatal(err)
	}
	if got != "v8:1+1" {
		t.Fatalf("got %q", got)
	}
}

func TestNewV8FactoryError(t *testing.T) {
	want := errors.New("no v8 here")
	RegisterV8(func() (V8Backend, error) { return nil, want })
	defer RegisterV8(nil)

	_, err := newV8()
	if !errors.Is(err, want) {
		t.Fatalf("got %v", err)
	}
}
