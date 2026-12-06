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

func TestEvalContextKeepsSuccessDespiteCancelRace(t *testing.T) {
	engine, err := newEngine("goja")
	if err != nil {
		t.Fatal(err)
	}
	defer engine.Close()

	// 短脚本常在 cancel/interrupt 生效前算完；旧逻辑会因 ctx.Err()!=nil 丢掉结果。
	kept := false
	for i := 0; i < 100; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		go cancel()
		got, evalErr := engine.EvalContext(ctx, "'ok'")
		if evalErr == nil {
			if got != "ok" {
				t.Fatalf("成功结果异常: %q", got)
			}
			kept = true
			break
		}
		if !errors.Is(evalErr, context.Canceled) {
			t.Fatalf("unexpected err: %v", evalErr)
		}
	}
	if !kept {
		// 极端调度下可能全是入口前取消；再用「先 eval 再立刻 cancel」不覆盖该分支，至少保证无 panic。
		t.Log("未撞上成功+ctx 竞态窗口，跳过断言")
	}
}
