package dproxy

import (
	"fmt"
	"testing"
	"time"
)

func TestGetProxyCompactKeepsCap(t *testing.T) {
	p := newPool()
	p.SetLog(false)
	p.mu.Lock()
	p.started = true
	const n = 20
	for i := 0; i < n; i++ {
		proxy := fmt.Sprintf("http://10.0.0.%d:8080", i+1)
		p.seen[proxyKey(proxy)] = struct{}{}
		p.enqueueLocked(proxy)
	}
	cap0 := cap(p.entries)
	if cap0 < n {
		t.Fatalf("cap=%d want >=%d", cap0, n)
	}
	p.mu.Unlock()

	for i := 0; i < 80; i++ {
		got, err := p.GetProxy(0)
		if err != nil {
			t.Fatalf("GetProxy: %v", err)
		}
		p.mu.Lock()
		p.seen[proxyKey(got)] = struct{}{}
		p.enqueueLocked(got)
		if c := cap(p.entries); c > cap0 {
			p.mu.Unlock()
			t.Fatalf("cap grew after get+enqueue cycle %d: %d > %d", i, c, cap0)
		}
		p.mu.Unlock()
	}
}

func TestRemoveBansReenqueue(t *testing.T) {
	p := newPool()
	p.SetLog(false)
	p.SetBanTTL(60)
	proxy := "http://10.0.0.9:8080"

	p.mu.Lock()
	p.started = true
	p.seen[proxyKey(proxy)] = struct{}{}
	p.enqueueLocked(proxy)
	p.mu.Unlock()

	p.Remove(proxy)

	p.mu.Lock()
	if p.count != 0 {
		t.Fatalf("Remove should empty pool, count=%d", p.count)
	}
	if !p.isBannedLocked(proxyKey(proxy), time.Now()) {
		t.Fatal("should be banned")
	}
	p.seen[proxyKey(proxy)] = struct{}{}
	p.enqueueLocked(proxy)
	if p.count != 0 {
		t.Fatal("banned proxy must not re-enter pool")
	}
	if _, ok := p.seen[proxyKey(proxy)]; ok {
		t.Fatal("enqueueLocked should drop seen for banned proxy")
	}
	p.mu.Unlock()
}

func TestRemoveWithoutBanTTLOnlyDeletes(t *testing.T) {
	p := newPool()
	p.SetLog(false)
	p.SetBanTTL(0)
	proxy := "http://10.0.0.8:8080"

	p.mu.Lock()
	p.started = true
	p.seen[proxyKey(proxy)] = struct{}{}
	p.enqueueLocked(proxy)
	p.mu.Unlock()

	p.Remove(proxy)

	p.mu.Lock()
	if len(p.banned) != 0 {
		t.Fatalf("banTTL=0 should not ban, banned=%v", p.banned)
	}
	p.seen[proxyKey(proxy)] = struct{}{}
	p.enqueueLocked(proxy)
	if p.count != 1 {
		t.Fatalf("without ban should re-enter, count=%d", p.count)
	}
	p.mu.Unlock()
}
