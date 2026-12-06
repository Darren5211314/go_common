package dthread

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

var (
	// ErrNotStarted 线程池尚未启动。
	ErrNotStarted = errors.New("线程池未启动")
	// ErrStopped 线程池已停止。
	ErrStopped = errors.New("线程池已停止")
	// ErrNilTask 投递的任务为 nil。
	ErrNilTask = errors.New("任务为空")
	// ErrWaitTimeout 等待任务结果超时。
	ErrWaitTimeout = errors.New("等待任务超时")
	// ErrTaskCanceled 任务被强制停止取消（尚未执行）。
	ErrTaskCanceled = errors.New("任务已取消")
)

const workerIdleTick = 50 * time.Millisecond

// ThreadStats 瞬时与累计统计。
type ThreadStats struct {
	MaxWorkers int   // 当前最大线程数
	Running    int   // 正在执行的任务数
	Idle       int   // 空闲 worker 数
	Queued     int   // 队列中等待的任务数
	Done       int64 // 累计完成数（含失败）
	Fail       int64 // 累计失败数（返回 error 或 panic）
	Posted     int64 // 累计投递数
}

// Task 可等待结果的任务句柄。
type Task struct {
	done   chan struct{}
	result any
	err    error

	doneOnce sync.Once
}

func (t *Task) finish(result any, err error) {
	t.doneOnce.Do(func() {
		t.result = result
		t.err = err
		close(t.done)
	})
}

// Wait 阻塞直到任务完成。
func (t *Task) Wait() (any, error) {
	if t == nil {
		return nil, ErrNilTask
	}
	<-t.done
	return t.result, t.err
}

// WaitTimeout 最多等待秒数；超时返回错误。
func (t *Task) WaitTimeout(sec int) (any, error) {
	if t == nil {
		return nil, ErrNilTask
	}
	if sec < 0 {
		return t.Wait()
	}
	choice := time.NewTimer(time.Duration(sec) * time.Second)
	defer choice.Stop()
	select {
	case <-t.done:
		return t.result, t.err
	case <-choice.C:
		return nil, ErrWaitTimeout
	}
}

type internalTask struct {
	noResult   func()
	withResult func() (any, error)
	handle     *Task
}

// ThreadPool 可伸缩 worker 池。
type ThreadPool struct {
	mu sync.Mutex

	maxWorkers  int
	liveWorkers int
	running     int
	queueCap    int

	queue  chan *internalTask
	quitCh chan struct{}

	started bool
	stopped bool
	paused  bool
	force   bool

	pauseCond *sync.Cond
	// taskWG 记录已入队但未完成的任务数（含执行中），用于无轮询地等待排空。
	taskWG sync.WaitGroup

	submitCtx    context.Context
	submitCancel context.CancelFunc
	taskCtx      context.Context
	taskCanceled context.CancelFunc

	workerWait sync.WaitGroup
	workerGIDs sync.Map // worker goroutine id → struct{}，用于检测任务内 Stop 死锁

	Submitted atomic.Int64 // 累计投递任务数
	Completed atomic.Int64 // 累计完成任务数
	Failed    atomic.Int64 // 累计失败任务数
}

// Create 创建线程池；最大线程数 <=0 时为 1。默认队列容量 = 最大*4。
func newClient(maxWorkers int) *ThreadPool {
	if maxWorkers <= 0 {
		maxWorkers = 1
	}
	submitCtx, submitCancel := context.WithCancel(context.Background())
	taskCtx, taskCanceled := context.WithCancel(context.Background())
	p := &ThreadPool{
		maxWorkers:   maxWorkers,
		queueCap:     maxWorkers * 4,
		submitCtx:    submitCtx,
		submitCancel: submitCancel,
		taskCtx:      taskCtx,
		taskCanceled: taskCanceled,
	}
	p.pauseCond = sync.NewCond(&p.mu)
	return p
}

// SetQueueSize 仅启动前有效。
func (p *ThreadPool) SetQueueSize(capacity int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.started {
		return
	}
	if capacity < 1 {
		capacity = 1
	}
	p.queueCap = capacity
}

// TaskContext 返回任务 context（仅强制停止时 cancel）。
func (p *ThreadPool) TaskContext() context.Context {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.taskCtx
}

// Start 启动 worker。
func (p *ThreadPool) Start() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.stopped {
		return ErrStopped
	}
	if p.started {
		return nil
	}
	p.queue = make(chan *internalTask, p.queueCap)
	p.quitCh = make(chan struct{})
	p.started = true
	for i := 0; i < p.maxWorkers; i++ {
		p.startWorkersLocked()
	}
	return nil
}

func (p *ThreadPool) startWorkersLocked() {
	p.liveWorkers++
	p.workerWait.Add(1)
	go p.workerLoop()
}

// SetMaxWorkers 动态扩缩。
func (p *ThreadPool) SetMaxWorkers(count int) {
	if count <= 0 {
		count = 1
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.maxWorkers = count
	if !p.started || p.stopped {
		return
	}
	for p.liveWorkers < p.maxWorkers {
		p.startWorkersLocked()
	}
	p.pauseCond.Broadcast()
}

// Pause 暂停 worker 取任务；已在执行的任务继续跑完。
func (p *ThreadPool) Pause() {
	p.mu.Lock()
	p.paused = true
	p.mu.Unlock()
}

// Resume 恢复取任务。
func (p *ThreadPool) Resume() {
	p.mu.Lock()
	p.paused = false
	p.pauseCond.Broadcast()
	p.mu.Unlock()
}

func (p *ThreadPool) canSubmitLocked() error {
	if !p.started {
		return ErrNotStarted
	}
	if p.stopped {
		return ErrStopped
	}
	return nil
}

func (p *ThreadPool) submitInternal(item *internalTask) error {
	p.mu.Lock()
	if err := p.canSubmitLocked(); err != nil {
		p.mu.Unlock()
		return err
	}
	queue := p.queue
	submitCtx := p.submitCtx
	// 在持锁时登记任务，确保 Stop 的 Wait 不会与 Add 发生竞争。
	p.taskWG.Add(1)
	p.mu.Unlock()

	select {
	case queue <- item:
		p.Submitted.Add(1)
		return nil
	case <-submitCtx.Done():
		p.taskWG.Done()
		return ErrStopped
	}
}

// Post 投递无返回值任务；队列满时阻塞。
func (p *ThreadPool) Post(task func()) error {
	if task == nil {
		return ErrNilTask
	}
	return p.submitInternal(&internalTask{noResult: task})
}

// PostTask 投递有返回值任务，返回可等待句柄。
func (p *ThreadPool) PostTask(task func() (any, error)) (*Task, error) {
	if task == nil {
		return nil, ErrNilTask
	}
	handle := &Task{done: make(chan struct{})}
	if err := p.submitInternal(&internalTask{withResult: task, handle: handle}); err != nil {
		handle.finish(nil, err)
		return handle, err
	}
	return handle, nil
}

// RunningCount 返回正在执行的任务数。
func (p *ThreadPool) RunningCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.running
}

// IdleCount 返回空闲 worker 数（暂停时仍按存活数减执行数计算）。
func (p *ThreadPool) IdleCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	idle := p.liveWorkers - p.running
	if idle < 0 {
		return 0
	}
	return idle
}

// QueueCount 返回队列中等待的任务数。
func (p *ThreadPool) QueueCount() int {
	p.mu.Lock()
	queue := p.queue
	p.mu.Unlock()
	if queue == nil {
		return 0
	}
	return len(queue)
}

// Stats 返回统计快照。
func (p *ThreadPool) Stats() ThreadStats {
	p.mu.Lock()
	max := p.maxWorkers
	running := p.running
	alive := p.liveWorkers
	queue := p.queue
	p.mu.Unlock()
	queued := 0
	if queue != nil {
		queued = len(queue)
	}
	idle := alive - running
	if idle < 0 {
		idle = 0
	}
	return ThreadStats{
		MaxWorkers: max,
		Running:    running,
		Idle:       idle,
		Queued:     queued,
		Done:       p.Completed.Load(),
		Fail:       p.Failed.Load(),
		Posted:     p.Submitted.Load(),
	}
}

func (p *ThreadPool) signalWorkersAndWait() {
	p.mu.Lock()
	if p.quitCh != nil {
		choice := p.quitCh
		p.quitCh = nil
		close(choice)
	}
	p.pauseCond.Broadcast()
	p.mu.Unlock()
	p.workerWait.Wait()
}

// Stop 拒绝新投递，排空队列并等待执行中结束。
// 若在池内任务中调用，则异步收尾，避免 taskWG 自我等待死锁。
func (p *ThreadPool) Stop() {
	p.mu.Lock()
	if !p.started || p.stopped {
		p.mu.Unlock()
		return
	}
	p.stopped = true
	p.force = false
	p.paused = false
	p.submitCancel()
	p.pauseCond.Broadcast()
	p.mu.Unlock()

	p.finishStop(p.fromWorker())
}

// ForceStop 拒绝新投递，丢弃排队任务，等待当前执行中结束。
// 若在池内任务中调用，则异步收尾，避免 taskWG 自我等待死锁。
func (p *ThreadPool) ForceStop() {
	p.mu.Lock()
	if !p.started || p.stopped {
		p.mu.Unlock()
		return
	}
	p.stopped = true
	p.force = true
	p.paused = false
	queue := p.queue
	p.submitCancel()
	p.taskCanceled()
	p.pauseCond.Broadcast()
	p.mu.Unlock()

	// 丢弃排队中的任务
drain:
	for {
		select {
		case item := <-queue:
			if item.handle != nil {
				item.handle.finish(nil, ErrTaskCanceled)
			}
			p.taskWG.Done()
		default:
			break drain
		}
	}

	p.finishStop(p.fromWorker())
}

func (p *ThreadPool) fromWorker() bool {
	_, ok := p.workerGIDs.Load(currentGID())
	return ok
}

func (p *ThreadPool) finishStop(async bool) {
	wait := func() {
		p.taskWG.Wait()
		p.signalWorkersAndWait()
	}
	if async {
		go wait()
		return
	}
	wait()
}

func currentGID() uint64 {
	var buf [64]byte
	n := runtime.Stack(buf[:], false)
	// "goroutine 123 [running]:..."
	const prefix = len("goroutine ")
	if n <= prefix {
		return 0
	}
	var id uint64
	for i := prefix; i < n; i++ {
		c := buf[i]
		if c < '0' || c > '9' {
			break
		}
		id = id*10 + uint64(c-'0')
	}
	return id
}

func (p *ThreadPool) workerLoop() {
	defer p.workerWait.Done()
	gid := currentGID()
	p.workerGIDs.Store(gid, struct{}{})
	defer p.workerGIDs.Delete(gid)

	idleTick := time.NewTicker(workerIdleTick)
	defer idleTick.Stop()

	for {
		p.mu.Lock()
		for p.paused && !p.stopped {
			p.pauseCond.Wait()
		}
		if p.liveWorkers > p.maxWorkers {
			p.liveWorkers--
			p.mu.Unlock()
			return
		}
		force := p.force
		queue := p.queue
		quitCh := p.quitCh
		p.mu.Unlock()

		if force || quitCh == nil {
			p.mu.Lock()
			p.liveWorkers--
			p.mu.Unlock()
			return
		}

		select {
		case <-quitCh:
			p.mu.Lock()
			p.liveWorkers--
			p.mu.Unlock()
			return
		case item := <-queue:
			p.mu.Lock()
			canceled := p.force
			if !canceled {
				p.running++
			}
			p.mu.Unlock()

			if canceled {
				if item.handle != nil {
					item.handle.finish(nil, ErrTaskCanceled)
				}
				p.taskWG.Done()
				continue
			}

			fail := p.runOne(item)

			p.mu.Lock()
			p.running--
			p.mu.Unlock()
			p.Completed.Add(1)
			if fail {
				p.Failed.Add(1)
			}
			p.taskWG.Done()
		case <-idleTick.C:
			// 空闲时复查暂停/缩容条件，复用同一个 Ticker 避免每轮新建 timer。
		}
	}
}

func (p *ThreadPool) runOne(item *internalTask) (fail bool) {
	defer func() {
		if resume := recover(); resume != nil {
			fail = true
			err := fmt.Errorf("任务panic: %v", resume)
			if item.handle != nil {
				item.handle.finish(nil, err)
			}
		}
	}()

	if item.withResult != nil {
		result, err := item.withResult()
		if item.handle != nil {
			item.handle.finish(result, err)
		}
		return err != nil
	}
	if item.noResult != nil {
		item.noResult()
	}
	return false
}
