package dload

// DownloadNS 文件下载命名空间。
type DownloadNS struct{}

// File 下载 url 到 path；opts 可省略（默认单连接、不限速、不续传）。
// 支持 Resume 断点续传、Concurrency 分片并发、LimitKBps 限速与 Progress 进度回调。
func (DownloadNS) File(url, path string, opts ...Options) (*Result, error) {
	var one Options
	if len(opts) > 0 {
		one = opts[0]
	}
	return Download(url, path, one)
}
