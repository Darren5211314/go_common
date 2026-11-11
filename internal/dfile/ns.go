package dfile

// FileNS 命名空间类型（根包以未导出别名挂到 var File）。
type FileNS struct{}

// Delete 永久删除文件或目录（目录递归删除）；路径为空返回 ErrEmptyPath。
func (FileNS) Delete(path string) error {
	return deleteFile(path)
}

// Move 移动文件或目录到 dst，目标父目录自动创建。
func (FileNS) Move(src, dst string) error {
	return moveFile(src, dst)
}

// Copy 复制文件到 dst，目标父目录自动创建。
func (FileNS) Copy(src, dst string) error {
	return copyFile(src, dst)
}

// Rename 重命名文件或目录；目标父目录自动创建。
func (FileNS) Rename(oldPath, newPath string) error {
	return renamePath(oldPath, newPath)
}

// Ext 返回文件扩展名（含点，如 ".txt"）；无扩展名返回空串。
func (FileNS) Ext(path string) string {
	return getExt(path)
}

// Exists 判断文件或目录是否存在。
func (FileNS) Exists(path string) bool {
	return fileExists(path)
}

// DirExists 判断目录是否存在。
func (FileNS) DirExists(path string) bool {
	return dirExists(path)
}

// Mkdir 递归创建目录（已存在不报错）。
func (FileNS) Mkdir(path string) error {
	return mkdir(path)
}

// ExeDir 返回当前可执行文件所在目录。
func (FileNS) ExeDir() string {
	return exeDir()
}

// Name 返回路径中的文件名；withExt 为 false 时去掉扩展名。
func (FileNS) Name(path string, withExt bool) string {
	return getFileName(path, withExt)
}

// SaveText 把一组字段写入文本文件（UTF-8）。
// sep 为字段分隔符，空则用 "----"；overwrite 为 false 追加（记录间换行、行末补 \n），
// 为 true 覆盖写；父目录自动创建。
func (FileNS) SaveText(path, sep string, overwrite bool, content ...string) error {
	return saveText(path, sep, overwrite, content...)
}

// Size 返回文件大小，unit 取 B/KB/MB/GB/TB（1024 进制，不区分大小写）。
func (FileNS) Size(path, unit string) (float64, error) {
	return getFileSize(path, unit)
}

// Trash 把文件或目录移入回收站（Windows 回收站 / Linux XDG Trash）。
func (FileNS) Trash(path string) error {
	return moveToTrash(path)
}
