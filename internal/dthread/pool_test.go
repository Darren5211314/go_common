package dthread

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestStopDrainsQueue(t *testing.T) {
	pool := newClient(3)
	if err := pool.Start(); err != nil {
		t.Fatal(err)
	}

	var finished atomic.Int64
	var wg sync.WaitGroup
	const total = 100
	for i := 0; i < total; i++ {
		wg.Add(1)
		if err := pool.Post(func() {
			defer wg.Done()
			finished.Add(1)
		}); err != nil {
			t.Fatal(err)
		}
	}

	pool.Stop()

	if got := finished.Load(); got != total {
		t.Fatalf("Stop 应执行全部任务，实际=%d", got)
	}
	wg.Wait()

	if err := pool.Post(func() {}); !errors.Is(err, ErrStopped) {
		t.Fatalf("Stop 后投递应返回 ErrStopped，实际=%v", err)
	}
	if stats := pool.Stats(); stats.Done < total {
		t.Fatalf("Done=%d", stats.Done)
	}
}

func TestForceStopCancelsQueued(t *testing.T) {
	pool := newClient(1)
	pool.Pause()
	if err := pool.Start(); err != nil {
		t.Fatal(err)
	}

	first, err := pool.PostTask(func() (any, error) { return "ok", nil })
	if err != nil {
		t.Fatal(err)
	}
	second, err := pool.PostTask(func() (any, error) { return "ok", nil })
	if err != nil {
		t.Fatal(err)
	}

	pool.ForceStop()

	if _, err := first.WaitTimeout(1); !errors.Is(err, ErrTaskCanceled) {
		t.Fatalf("first: want ErrTaskCanceled, got %v", err)
	}
	if _, err := second.WaitTimeout(1); !errors.Is(err, ErrTaskCanceled) {
		t.Fatalf("second: want ErrTaskCanceled, got %v", err)
	}
}

func TestPostTaskResult(t *testing.T) {
	pool := newClient(2)
	if err := pool.Start(); err != nil {
		t.Fatal(err)
	}
	defer pool.Stop()

	handle, err := pool.PostTask(func() (any, error) { return 42, nil })
	if err != nil {
		t.Fatal(err)
	}
	value, err := handle.WaitTimeout(2)
	if err != nil {
		t.Fatal(err)
	}
	if value.(int) != 42 {
		t.Fatalf("result=%v", value)
	}
}

func TestPauseResume(t *testing.T) {
	pool := newClient(1)
	if err := pool.Start(); err != nil {
		t.Fatal(err)
	}

	pool.Pause()
	var ran atomic.Bool
	if err := pool.Post(func() { ran.Store(true) }); err != nil {
		t.Fatal(err)
	}

	time.Sleep(30 * time.Millisecond)
	if ran.Load() {
		t.Fatal("暂停期间不应执行任务")
	}

	pool.Resume()
	deadline := time.Now().Add(2 * time.Second)
	for !ran.Load() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if !ran.Load() {
		t.Fatal("恢复后任务未执行")
	}
	pool.Stop()
}

func TestPostNilTask(t *testing.T) {
	pool := newClient(1)
	if err := pool.Post(nil); !errors.Is(err, ErrNilTask) {
		t.Fatalf("want ErrNilTask, got %v", err)
	}
	if _, err := pool.PostTask(nil); !errors.Is(err, ErrNilTask) {
		t.Fatalf("want ErrNilTask, got %v", err)
	}
	if err := pool.Post(func() {}); !errors.Is(err, ErrNotStarted) {
		t.Fatalf("want ErrNotStarted, got %v", err)
	}
}

func TestStopFromTaskDoesNotDeadlock(t *testing.T) {
	pool := newClient(2)
	if err := pool.Start(); err != nil {
		t.Fatal(err)
	}

	done := make(chan struct{})
	if err := pool.Post(func() {
		pool.Stop() // 旧实现会在 taskWG.Wait 上永久阻塞
		close(done)
	}); err != nil {
		t.Fatal(err)
	}

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("任务内 Stop 死锁")
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if err := pool.Post(func() {}); errors.Is(err, ErrStopped) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err := pool.Post(func() {}); !errors.Is(err, ErrStopped) {
		t.Fatalf("异步 Stop 后应拒绝投递，实际=%v", err)
	}
}
