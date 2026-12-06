package dload

import (
	"encoding/json"
	"os"
)

// partMeta 旁路完成标记，避免 Truncate 满尺寸的残缺 .part 被当成下完。
type partMeta struct {
	Size     int64 `json:"size"`
	Complete bool  `json:"complete"`
}

func metaPath(partPath string) string {
	return partPath + ".meta"
}

func writePartMeta(partPath string, size int64, complete bool) error {
	data, err := json.Marshal(partMeta{Size: size, Complete: complete})
	if err != nil {
		return err
	}
	return os.WriteFile(metaPath(partPath), data, 0o644)
}

func readPartMeta(partPath string) (partMeta, bool) {
	data, err := os.ReadFile(metaPath(partPath))
	if err != nil {
		return partMeta{}, false
	}
	var meta partMeta
	if err := json.Unmarshal(data, &meta); err != nil {
		return partMeta{}, false
	}
	return meta, true
}

func removePartMeta(partPath string) {
	_ = os.Remove(metaPath(partPath))
}

// isPartComplete 仅当 meta 标记 complete 且 size 一致时视为下完。
func isPartComplete(partPath string, expectSize int64) bool {
	meta, ok := readPartMeta(partPath)
	if !ok || !meta.Complete {
		return false
	}
	if expectSize >= 0 && meta.Size != expectSize {
		return false
	}
	return true
}

// clearIncompletePart 删除可能由 Truncate 造成的「大小对、内容空」残缺文件。
func clearIncompletePart(partPath string) {
	_ = os.Remove(partPath)
	removePartMeta(partPath)
}
