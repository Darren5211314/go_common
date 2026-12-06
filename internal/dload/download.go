// Package dload 提供带断点续传、分片并发、限速与进度回调的文件下载器。
package dload

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"gitee.com/darren8/go-private-modules/internal/dfile"
	"gitee.com/darren8/go-private-modules/internal/dhttp"
)

// Options 下载配置。
type Options struct {
	Path        string                  // 保存路径；以目录结尾或已存在目录时自动取 URL 文件名
	Concurrency int                     // 分片并发数；<=1 为单连接
	LimitKBps   int                     // 全局限速（KB/s）；<=0 不限速
	Resume      bool                    // true=存在 .part 时断点续传
	Retries     int                     // 每个请求最大尝试次数；<=0 用 3
	TimeoutSec  int                     // 单次请求超时秒；<=0 用 60
	Headers     map[string]string       // 额外请求头（如 Referer / Cookie）
	Proxy       string                  // 代理 URL；空=直连
	Fingerprint any                     // TLS 指纹（string 或 *dhttp.TLSProfile）；nil=普通客户端
	Progress    func(done, total int64) // 进度回调；total<0 表示不确定
}

// Result 下载结果。
type Result struct {
	Path        string // 最终保存路径
	Size        int64  // 文件总字节数；未知为 -1
	ContentType string // 响应 Content-Type
	Resumed     bool   // 是否从已有 .part 续传
}

// Download 下载 url 到 opts.Path。
func Download(rawURL, path string, opts Options) (*Result, error) {
	if strings.TrimSpace(rawURL) == "" {
		return nil, dhttp.ErrEmptyURL
	}
	if strings.TrimSpace(path) == "" {
		return nil, dfile.ErrEmptyPath
	}
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	target := resolvePath(path, parsed)

	retries := opts.Retries
	if retries <= 0 {
		retries = 3
	}
	timeout := time.Duration(opts.TimeoutSec) * time.Second
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	doer, err := dhttp.NewDoer(timeout, opts.Proxy, opts.Fingerprint)
	if err != nil {
		return nil, err
	}
	defer dhttp.CloseIdle(doer)

	limiter := newLimiter(opts.LimitKBps)
	info, err := probe(doer, rawURL, opts.Headers, retries)
	if err != nil {
		return nil, err
	}

	partPath := target + ".part"
	resumeFrom := int64(0)
	if opts.Resume {
		if stat, statErr := os.Stat(partPath); statErr == nil && stat.Size() > 0 {
			resumeFrom = stat.Size()
		}
	}
	if info.size >= 0 && resumeFrom >= info.size {
		if isPartComplete(partPath, info.size) {
			// 已下载完整且有完成标记，直接转为正式文件。
			if err := os.Rename(partPath, target); err != nil {
				return nil, err
			}
			removePartMeta(partPath)
			return &Result{Path: target, Size: info.size, ContentType: info.contentType, Resumed: true}, nil
		}
		// Truncate 满尺寸但未完成：清掉残缺 .part，避免静默坏文件。
		clearIncompletePart(partPath)
		resumeFrom = 0
	}
	if resumeFrom > 0 && !info.rangeOK {
		resumeFrom = 0
	}

	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return nil, err
	}

	result := &Result{Path: target, Size: info.size, ContentType: info.contentType, Resumed: resumeFrom > 0}

	switch {
	case info.rangeOK && info.size > 0 && opts.Concurrency > 1:
		err = downloadChunks(doer, rawURL, partPath, info, resumeFrom, opts, retries, limiter)
	case info.rangeOK && info.size > 0 && resumeFrom > 0:
		err = downloadRange(doer, rawURL, partPath, info, resumeFrom, opts, retries, limiter)
	default:
		err = downloadSingle(doer, rawURL, partPath, opts, retries, limiter)
		resumeFrom = 0
	}
	if err != nil {
		return nil, err
	}
	if info.size >= 0 {
		_ = writePartMeta(partPath, info.size, true)
	}
	if err := os.Rename(partPath, target); err != nil {
		return nil, err
	}
	removePartMeta(partPath)
	return result, nil
}

// resolvePath 处理“保存到目录”的情况。
func resolvePath(path string, parsed *url.URL) string {
	info, err := os.Stat(path)
	isDir := (err == nil && info.IsDir()) ||
		strings.HasSuffix(path, "/") || strings.HasSuffix(path, "\\")
	if !isDir {
		return path
	}
	name := filepath.Base(parsed.Path)
	if name == "" || name == "/" || name == "." {
		name = "download"
	}
	return filepath.Join(path, name)
}

// remoteInfo 探测结果。
type remoteInfo struct {
	size        int64 // 总字节数；-1 未知
	rangeOK     bool  // 是否支持 Range
	contentType string
}

// probe 通过 HEAD（失败则 Range GET）获取文件大小与 Range 支持情况。
func probe(doer dhttp.Doer, rawURL string, headers map[string]string, retries int) (*remoteInfo, error) {
	info := &remoteInfo{size: -1}
	build := func(method, rangeHeader string) (*http.Request, error) {
		req, err := http.NewRequest(method, rawURL, nil)
		if err != nil {
			return nil, err
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		if rangeHeader != "" {
			req.Header.Set("Range", rangeHeader)
		}
		return req, nil
	}

	req, err := build(http.MethodHead, "")
	if err != nil {
		return nil, err
	}
	resp, err := doWithRetry(doer, req, retries, nil)
	if err == nil {
		defer resp.Body.Close()
		if resp.StatusCode >= 200 && resp.StatusCode < 400 {
			info.contentType = resp.Header.Get("Content-Type")
			info.size = resp.ContentLength
			info.rangeOK = strings.Contains(strings.ToLower(resp.Header.Get("Accept-Ranges")), "bytes")
		}
	}

	if info.size >= 0 && info.rangeOK {
		return info, nil
	}
	// HEAD 不可用或信息不全时用 Range 探测。
	req, err = build(http.MethodGet, "bytes=0-0")
	if err != nil {
		return nil, err
	}
	resp, err = doWithRetry(doer, req, retries, nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusPartialContent {
		info.rangeOK = true
		info.size = parseContentRange(resp.Header.Get("Content-Range"))
	} else if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		info.size = resp.ContentLength
	}
	if info.contentType == "" {
		info.contentType = resp.Header.Get("Content-Type")
	}
	return info, nil
}

// parseContentRange 解析 "bytes 0-0/1234" 中的总长度。
func parseContentRange(value string) int64 {
	index := strings.LastIndex(value, "/")
	if index < 0 {
		return -1
	}
	size, err := strconv.ParseInt(strings.TrimSpace(value[index+1:]), 10, 64)
	if err != nil {
		return -1
	}
	return size
}

// downloadSingle 单连接下载（支持服务端忽略 Range 时从头写）。
func downloadSingle(doer dhttp.Doer, rawURL, partPath string, opts Options, retries int, limiter *limiter) error {
	req, err := newGetRequest(rawURL, opts.Headers, 0)
	if err != nil {
		return err
	}
	var progress *progressTracker
	file, err := os.OpenFile(partPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	resp, err := doWithRetry(doer, req, retries, func(resp *http.Response) bool {
		return resp.StatusCode >= 200 && resp.StatusCode < 300
	})
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	total := resp.ContentLength
	if total < 0 {
		total = -1
	}
	progress = newProgressTracker(0, total, opts.Progress)
	return copyWithLimit(file, resp.Body, limiter, progress)
}

// downloadRange 单连接续传：从已有 .part 末尾继续。
func downloadRange(doer dhttp.Doer, rawURL, partPath string, info *remoteInfo, resumeFrom int64, opts Options, retries int, limiter *limiter) error {
	req, err := newGetRequest(rawURL, opts.Headers, resumeFrom)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(partPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()

	resp, err := doWithRetry(doer, req, retries, func(resp *http.Response) bool {
		return resp.StatusCode == http.StatusPartialContent
	})
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	progress := newProgressTracker(resumeFrom, info.size, opts.Progress)
	return copyWithLimit(file, resp.Body, limiter, progress)
}

// chunk 分片任务。
type chunk struct {
	start int64
	end   int64 // 含
}

// downloadChunks 分片并发下载：每个分片写文件对应偏移，全部完成后合并为正式文件。
func downloadChunks(doer dhttp.Doer, rawURL, partPath string, info *remoteInfo, resumeFrom int64, opts Options, retries int, limiter *limiter) error {
	file, err := os.OpenFile(partPath, os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	if resumeFrom == 0 {
		if err = file.Truncate(0); err != nil {
			return err
		}
	}
	if err = file.Truncate(info.size); err != nil {
		return err
	}
	// Truncate 后 Size 已是完整值；标记未完成，防止失败后续传误判成功。
	if err = writePartMeta(partPath, info.size, false); err != nil {
		return err
	}

	workers := opts.Concurrency
	if workers < 2 {
		workers = 2
	}
	chunks := splitChunks(info.size, workers)
	progress := newProgressTracker(resumeFrom, info.size, opts.Progress)

	var (
		wg       sync.WaitGroup
		errOnce  sync.Once
		firstErr error
	)
	for _, item := range chunks {
		item := item
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := downloadChunk(doer, rawURL, file, item, opts.Headers, retries, limiter, progress); err != nil {
				errOnce.Do(func() { firstErr = err })
			}
		}()
	}
	wg.Wait()
	return firstErr
}

// downloadChunk 下载单个分片并写入指定偏移。
func downloadChunk(doer dhttp.Doer, rawURL string, file *os.File, item chunk, headers map[string]string, retries int, limiter *limiter, progress *progressTracker) error {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", item.start, item.end))

	resp, err := doWithRetry(doer, req, retries, func(resp *http.Response) bool {
		return resp.StatusCode == http.StatusPartialContent
	})
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	writer := &offsetWriter{file: file, offset: item.start}
	return copyWithLimit(writer, resp.Body, limiter, progress)
}

// offsetWriter 把顺序写入落到文件的指定起始偏移。
type offsetWriter struct {
	file   *os.File
	offset int64
}

// Write 从当前偏移写入并前移。
func (w *offsetWriter) Write(p []byte) (int, error) {
	n, err := w.file.WriteAt(p, w.offset)
	w.offset += int64(n)
	return n, err
}

// splitChunks 把总长度均分为若干段（最后一段补足余数）。
func splitChunks(size int64, workers int) []chunk {
	if workers < 1 {
		workers = 1
	}
	chunkSize := size / int64(workers)
	if chunkSize == 0 {
		chunkSize = 1
	}
	chunks := make([]chunk, 0, workers)
	for start := int64(0); start < size; start += chunkSize {
		end := start + chunkSize - 1
		if end >= size {
			end = size - 1
		}
		chunks = append(chunks, chunk{start: start, end: end})
	}
	return chunks
}

// newGetRequest 构造带可选 Range 的 GET 请求。
func newGetRequest(rawURL string, headers map[string]string, offset int64) (*http.Request, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if offset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	}
	return req, nil
}

// doWithRetry 执行请求并按需重试；accept 返回 false 视为失败。
func doWithRetry(doer dhttp.Doer, req *http.Request, retries int, accept func(*http.Response) bool) (*http.Response, error) {
	if retries <= 0 {
		retries = 3
	}
	var lastErr error
	for attempt := 0; attempt < retries; attempt++ {
		resp, err := doer.Do(req.Clone(req.Context()))
		if err == nil && (accept == nil || accept(resp)) {
			return resp, nil
		}
		if err != nil {
			lastErr = err
		} else {
			resp.Body.Close()
			lastErr = fmt.Errorf("HTTP状态异常: %s", resp.Status)
		}
		time.Sleep(time.Duration(attempt+1) * 300 * time.Millisecond)
	}
	if lastErr == nil {
		lastErr = errors.New("下载失败")
	}
	return nil, lastErr
}

// copyWithLimit 边拷贝边限速并上报进度。
func copyWithLimit(dst io.Writer, src io.Reader, limiter *limiter, progress *progressTracker) error {
	buf := make([]byte, 32*1024)
	for {
		n, readErr := src.Read(buf)
		if n > 0 {
			if _, err := dst.Write(buf[:n]); err != nil {
				return err
			}
			limiter.take(n)
			progress.add(int64(n))
		}
		if readErr == io.EOF {
			return nil
		}
		if readErr != nil {
			return readErr
		}
	}
}

// progressTracker 聚合并发分片的进度。
type progressTracker struct {
	mu       sync.Mutex
	done     int64
	total    int64
	callback func(done, total int64)
}

// newProgressTracker 创建进度跟踪器并立即回调一次。
func newProgressTracker(done, total int64, callback func(done, total int64)) *progressTracker {
	tracker := &progressTracker{done: done, total: total, callback: callback}
	if callback != nil {
		callback(done, total)
	}
	return tracker
}

// add 累加字节数并触发回调。
func (p *progressTracker) add(n int64) {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.done += n
	done, total, callback := p.done, p.total, p.callback
	p.mu.Unlock()
	if callback != nil {
		callback(done, total)
	}
}

// limiter 简单令牌桶限速器；limitKBps<=0 时不限速。
type limiter struct {
	mu       sync.Mutex
	bytesPer int64 // 每秒允许字节数
	start    time.Time
	sent     int64
}

// newLimiter 创建限速器。
func newLimiter(limitKBps int) *limiter {
	if limitKBps <= 0 {
		return &limiter{}
	}
	return &limiter{bytesPer: int64(limitKBps) * 1024, start: time.Now()}
}

// take 按累计字节数阻塞，保证整体速率不超过限制。
func (l *limiter) take(n int) {
	if l == nil || l.bytesPer <= 0 {
		return
	}
	l.mu.Lock()
	l.sent += int64(n)
	expected := time.Duration(float64(l.sent)/float64(l.bytesPer)*float64(time.Second)) - time.Since(l.start)
	l.mu.Unlock()
	if expected > 0 {
		time.Sleep(expected)
	}
}
