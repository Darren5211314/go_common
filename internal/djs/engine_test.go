package djs

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestEvalAndVars(t *testing.T) {
	engine, err := newEngine("goja")
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()

	got, err := engine.Eval("1 + 2")
	if err != nil {
		t.Fatal(err)
	}
	if got != "3" {
		t.Fatalf("eval=%q", got)
	}

	if err = engine.SetVar("n", 7); err != nil {
		t.Fatal(err)
	}
	value, err := engine.GetInt("n")
	if err != nil {
		t.Fatal(err)
	}
	if value != 7 {
		t.Fatalf("GetInt=%d", value)
	}
	if _, err = engine.GetInt("missing"); !errors.Is(err, ErrVarNotFound) {
		t.Fatalf("want ErrVarNotFound, got %v", err)
	}

	engine.Close()
	if _, err = engine.Eval("1"); !errors.Is(err, ErrClosed) {
		t.Fatalf("want ErrClosed, got %v", err)
	}
}

func TestEvalContextCancel(t *testing.T) {
	engine, err := newEngine("goja")
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	if _, err = engine.EvalContext(ctx, "while (true) {}"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("want DeadlineExceeded, got %v", err)
	}

	// goja 中断后引擎应仍可复用
	got, err := engine.Eval("2 + 2")
	if err != nil {
		t.Fatalf("复用失败: %v", err)
	}
	if got != "4" {
		t.Fatalf("after interrupt=%q", got)
	}
}

func TestEvalContextNormal(t *testing.T) {
	engine, err := newEngine("goja")
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()

	got, err := engine.EvalContext(context.Background(), "'ok'")
	if err != nil {
		t.Fatal(err)
	}
	if got != "ok" {
		t.Fatalf("eval=%q", got)
	}
}
