package dproxy

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gitee.com/darren8/go-private-modules/internal/dlog"
)

var (
	// ErrNotStarted 代理池尚未启动。
	ErrNotStarted = errors.New("代理池未启动")
	// ErrClosed 代理池已关闭。
	ErrClosed = errors.New("代理池已关闭")
	// ErrGetTimeout 在给定时间内未取到代理。
	ErrGetTimeout = errors.New("获取代理超时")
	// ErrNoLink 未设置代理链接。
	ErrNoLink = errors.New("未设置代理链接")
)

// ProxyStats 代理池运行统计。
type ProxyStats struct {
	LinkCount  int64 // 从链接累计获取的代理数
	VerifyOK   int64 // 验证成功累计数
	VerifyFail int64 // 验证失败累计数
	Verifying  int64 // 当前正在验证的数量
	PoolCount  int64 // 池中当前可用数量
	GetCount   int64 // 累计取出次数
	Expired    int64 // 累计过期剔除数量
}

type poolEntry struct {
	proxy    string
	expireAt time.Time // 零值表示不过期
}

// ProxyPool 有状态代理池；Create 后先配置再 Start，用完 Close。
type ProxyPool struct {
	mu       sync.Mutex
	cond     *sync.Cond
	closeCh  chan struct{}
	refillCh chan struct{}
	verifyCh chan string

	started bool
	closed  bool

	proxyLink     string
	capacity      int
	verifyEnabled bool
	verifyTimeout time.Duration
	ttlSec        time.Duration
	verifyWorkers int
	fetchInterval time.Duration
	verifyURL     string
	defaultScheme string
	httpClient    *http.Client

	entries []poolEntry
	seen    map[string]struct{} // 池中或验证中

	linkCount  atomic.Int64
	VerifyOK   atomic.Int64 // 验证成功累计数
	VerifyFail atomic.Int64 // 验证失败累计数
	Verifying  atomic.Int64 // 当前正在验证的数量
	getCount   atomic.Int64
	Expired    atomic.Int64 // 累计过期剔除数量
	logEnabled atomic.Bool

	wg sync.WaitGroup
}

// newPool 创建未启动的代理池（带默认配置）。
func newPool() *ProxyPool {
	p := &ProxyPool{
		closeCh:       make(chan struct{}),
		refillCh:      make(chan struct{}, 1),
		capacity:      20,
		verifyEnabled: true,
		verifyTimeout: 5 * time.Second,
		ttlSec:        0,
		verifyWorkers: 5,
		fetchInterval: 3 * time.Second,
		verifyURL:     "https://httpbin.org/ip",
		defaultScheme: "http",
		seen:          make(map[string]struct{}),
		httpClient:    &http.Client{Timeout: 15 * time.Second},
	}
	p.logEnabled.Store(true)
	p.cond = sync.NewCond(&p.mu)
	return p
}

// SetLog 控制是否输出拉取/验证/取出等运行日志；默认 true。
func (p *ProxyPool) SetLog(enable bool) {
	p.logEnabled.Store(enable)
}

func (p *ProxyPool) logInfow(msg string, keysAndValues ...any) {
	if !p.logEnabled.Load() {
		return
	}
	dlog.Sugar().Infow(msg, keysAndValues...)
}

func (p *ProxyPool) logWarnw(msg string, keysAndValues ...any) {
	if !p.logEnabled.Load() {
		return
	}
	dlog.Sugar().Warnw(msg, keysAndValues...)
}

// SetProxy 设置代理来源链接（每行一个代理，可带 scheme）。
func (p *ProxyPool) SetProxy(link string) {
	p.mu.Lock()
	p.proxyLink = strings.TrimSpace(link)
	p.mu.Unlock()
}

// SetPoolNum 设置池容量；<1 时按 1 处理，并立即触发补充。
func (p *ProxyPool) SetPoolNum(capacity int) {
	if capacity < 1 {
		capacity = 1
	}
	p.mu.Lock()
	p.capacity = capacity
	p.mu.Unlock()
	p.notifyRefill()
}

// SetVerify 设置是否在入池前验证代理可用性；默认 true。
func (p *ProxyPool) SetVerify(verify bool) {
	p.mu.Lock()
	p.verifyEnabled = verify
	p.mu.Unlock()
}

// SetVerifyTimeout 设置单个代理的验证超时秒数；<=0 时按 5 秒处理。
func (p *ProxyPool) SetVerifyTimeout(sec int) {
	if sec <= 0 {
		sec = 5
	}
	p.mu.Lock()
	p.verifyTimeout = time.Duration(sec) * time.Second
	p.mu.Unlock()
}

// SetTTL 设置代理过期秒数；<=0 表示不主动过期（仅在取出时剔除到期项）。
func (p *ProxyPool) SetTTL(sec int) {
	p.mu.Lock()
	if sec <= 0 {
		p.ttlSec = 0
	} else {
		p.ttlSec = time.Duration(sec) * time.Second
	}
	p.mu.Unlock()
}

// SetVerifyWorkers 设置并发验证协程数；<1 时按 1 处理（需在 Start 前调用）。
func (p *ProxyPool) SetVerifyWorkers(count int) {
	if count < 1 {
		count = 1
	}
	p.mu.Lock()
	p.verifyWorkers = count
	p.mu.Unlock()
}

// SetGetInterval 设置两次链接拉取的最小间隔秒数；<=0 时按 3 秒处理。
func (p *ProxyPool) SetGetInterval(sec int) {
	if sec <= 0 {
		sec = 3
	}
	p.mu.Lock()
	p.fetchInterval = time.Duration(sec) * time.Second
	p.mu.Unlock()
}

// SetVerifyURL 设置验证代理所用的目标 URL（默认 httpbin.org/ip）。
func (p *ProxyPool) SetVerifyURL(url string) {
	p.mu.Lock()
	p.verifyURL = strings.TrimSpace(url)
	p.mu.Unlock()
}

// SetProxyType 设置代理默认协议（http/https/socks5/socks5h）；非法值回落 http。
func (p *ProxyPool) SetProxyType(scheme string) {
	scheme, err := normalizeScheme(scheme)
	if err != nil {
		scheme = "http"
	}
	p.mu.Lock()
	p.defaultScheme = scheme
	p.mu.Unlock()
}

func (p *ProxyPool) notifyRefill() {
	select {
	case p.refillCh <- struct{}{}:
	default:
	}
}

// Start 启动拉取与验证协程。
func (p *ProxyPool) Start() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return ErrClosed
	}
	if p.started {
		return nil
	}
	if p.proxyLink == "" {
		return ErrNoLink
	}
	workers := p.verifyWorkers
	p.verifyCh = make(chan string, workers*2)
	p.started = true

	p.wg.Add(1)
	go p.fetchLoop()

	for i := 0; i < workers; i++ {
		p.wg.Add(1)
		go p.verifyLoop()
	}
	p.notifyRefill()
	return nil
}

// Close 停止工作协程并唤醒等待中的获取。
func (p *ProxyPool) Close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	close(p.closeCh)
	p.cond.Broadcast()
	p.mu.Unlock()
	p.wg.Wait()
}

func (p *ProxyPool) purgeExpiredLocked(now time.Time) {
	newList := p.entries[:0]
	for _, item := range p.entries {
		if !item.expireAt.IsZero() && !now.Before(item.expireAt) {
			delete(p.seen, proxyKey(item.proxy))
			p.Expired.Add(1)
			continue
		}
		newList = append(newList, item)
	}
	p.entries = newList
}

func (p *ProxyPool) availableLocked() int {
	return len(p.entries)
}

func (p *ProxyPool) needRefillLocked() bool {
	return p.availableLocked()+int(p.Verifying.Load()) < p.capacity
}

// GetProxy 取出一个代理；waitTime=-1 一直等，>=0 为超时秒数。
func (p *ProxyPool) GetProxy(waitTime int) (string, error) {
	deadline := time.Time{}
	if waitTime >= 0 {
		deadline = time.Now().Add(time.Duration(waitTime) * time.Second)
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.started {
		return "", ErrNotStarted
	}

	for {
		if p.closed {
			return "", ErrClosed
		}
		p.purgeExpiredLocked(time.Now())
		if len(p.entries) > 0 {
			item := p.entries[0]
			p.entries = p.entries[1:]
			delete(p.seen, proxyKey(item.proxy))
			taken := p.getCount.Add(1)
			remain := len(p.entries)
			if p.needRefillLocked() {
				p.notifyRefill()
			}
			p.logInfow("取出代理", "proxy", item.proxy, "已取出", taken, "池剩余", remain)
			return item.proxy, nil
		}
		p.notifyRefill()
		if waitTime >= 0 && !deadline.IsZero() && !time.Now().Before(deadline) {
			return "", ErrGetTimeout
		}
		if waitTime >= 0 && !deadline.IsZero() {
			remain := time.Until(deadline)
			if remain <= 0 {
				return "", ErrGetTimeout
			}
			timer := time.AfterFunc(remain, func() {
				p.mu.Lock()
				p.cond.Broadcast()
				p.mu.Unlock()
			})
			p.cond.Wait()
			timer.Stop()
			continue
		}
		p.cond.Wait()
	}
}

// Stats 返回当前统计快照（会先剔除已过期代理）。
func (p *ProxyPool) Stats() ProxyStats {
	p.mu.Lock()
	p.purgeExpiredLocked(time.Now())
	ok := int64(len(p.entries))
	p.mu.Unlock()
	return ProxyStats{
		LinkCount:  p.linkCount.Load(),
		VerifyOK:   p.VerifyOK.Load(),
		VerifyFail: p.VerifyFail.Load(),
		Verifying:  p.Verifying.Load(),
		PoolCount:  ok,
		GetCount:   p.getCount.Load(),
		Expired:    p.Expired.Load(),
	}
}

func (p *ProxyPool) fetchLoop() {
	defer p.wg.Done()
	failStreak := 0
	var lastFetch time.Time

	for {
		select {
		case <-p.closeCh:
			return
		case <-p.refillCh:
		}

		for {
			select {
			case <-p.closeCh:
				return
			default:
			}

			p.mu.Lock()
			need := p.needRefillLocked()
			link := p.proxyLink
			interval := p.fetchInterval
			defaultScheme := p.defaultScheme
			needVerify := p.verifyEnabled
			p.mu.Unlock()

			if !need {
				break
			}

			now := time.Now()
			if !lastFetch.IsZero() {
				wait := interval - now.Sub(lastFetch)
				if wait > 0 {
					choice := time.NewTimer(wait)
					select {
					case <-p.closeCh:
						choice.Stop()
						return
					case <-choice.C:
					}
				}
			}

			err := p.fetchOnce(link, defaultScheme, needVerify)
			lastFetch = time.Now()
			if err != nil {
				failStreak++
				p.logWarnw("从链接拉取代理失败", "err", err)
				backoff := time.Duration(1<<minInt(failStreak-1, 5)) * time.Second
				if backoff > 60*time.Second {
					backoff = 60 * time.Second
				}
				choice := time.NewTimer(backoff)
				select {
				case <-p.closeCh:
					choice.Stop()
					return
				case <-choice.C:
				}
				continue
			}
			failStreak = 0
		}
	}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func (p *ProxyPool) fetchOnce(link, defaultScheme string, needVerify bool) error {
	resp, err := p.httpClient.Get(link)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		return errors.New("代理链接返回错误状态码")
	}

	// 一次性加锁完成「去重 + 容量判断 + 入池/待验证」，避免逐行加锁。
	var toVerify []string
	added := 0
	closedHit := false
	lines := strings.Split(string(body), "\n")

	p.mu.Lock()
	for _, line := range lines {
		proxy, parseErr := parseProxyLine(line, defaultScheme)
		if parseErr != nil {
			continue
		}
		k := proxyKey(proxy)
		if _, exists := p.seen[k]; exists {
			continue
		}
		if p.closed {
			closedHit = true
			break
		}
		if !p.needRefillLocked() {
			break
		}
		p.seen[k] = struct{}{}
		p.linkCount.Add(1)
		added++
		if needVerify {
			p.Verifying.Add(1)
			toVerify = append(toVerify, proxy)
		} else {
			p.enqueueLocked(proxy)
		}
	}
	avail := len(p.entries)
	p.mu.Unlock()

	// 锁外投递验证任务，避免阻塞拉取协程期间其他读写。
	pending := toVerify
	for i, proxy := range toVerify {
		select {
		case <-p.closeCh:
			p.rollbackPending(pending[i:])
			return ErrClosed
		case p.verifyCh <- proxy:
		}
	}
	if closedHit {
		return ErrClosed
	}

	if added > 0 {
		p.logInfow("从链接获取代理",
			"本轮新增", added,
			"验证", needVerify,
			"池可用", avail,
			"正在验证", p.Verifying.Load(),
		)
	}
	return nil
}

// rollbackPending 回滚未能投递的待验证代理（撤销 seen 与 Verifying 计数）。
func (p *ProxyPool) rollbackPending(proxies []string) {
	if len(proxies) == 0 {
		return
	}
	p.Verifying.Add(-int64(len(proxies)))
	p.mu.Lock()
	for _, proxy := range proxies {
		delete(p.seen, proxyKey(proxy))
	}
	p.mu.Unlock()
}

func (p *ProxyPool) enqueueLocked(proxy string) {
	expired := time.Time{}
	if p.ttlSec > 0 {
		expired = time.Now().Add(p.ttlSec)
	}
	p.entries = append(p.entries, poolEntry{proxy: proxy, expireAt: expired})
	p.cond.Broadcast()
}

func (p *ProxyPool) verifyLoop() {
	defer p.wg.Done()
	for {
		select {
		case <-p.closeCh:
			return
		case proxy, ok := <-p.verifyCh:
			if !ok {
				return
			}
			p.mu.Lock()
			timeout := p.verifyTimeout
			url := p.verifyURL
			alive := p.ttlSec
			closed := p.closed
			p.mu.Unlock()
			if closed {
				p.Verifying.Add(-1)
				p.mu.Lock()
				delete(p.seen, proxyKey(proxy))
				p.mu.Unlock()
				continue
			}

			p.logInfow("正在验证代理", "proxy", proxy)
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			err := verifyProxy(ctx, proxy, url, timeout)
			cancel()
			p.Verifying.Add(-1)

			p.mu.Lock()
			if err != nil || p.closed {
				delete(p.seen, proxyKey(proxy))
				if err != nil {
					p.VerifyFail.Add(1)
				}
				if p.needRefillLocked() {
					p.notifyRefill()
				}
				p.mu.Unlock()
				if err != nil {
					p.logWarnw("代理验证失败", "proxy", proxy, "err", err)
				}
				continue
			}
			expired := time.Time{}
			if alive > 0 {
				expired = time.Now().Add(alive)
			}
			p.entries = append(p.entries, poolEntry{proxy: proxy, expireAt: expired})
			p.VerifyOK.Add(1)
			avail := len(p.entries)
			p.cond.Broadcast()
			if p.needRefillLocked() {
				p.notifyRefill()
			}
			p.mu.Unlock()
			p.logInfow("代理验证成功", "proxy", proxy, "池可用", avail)
		}
	}
}
