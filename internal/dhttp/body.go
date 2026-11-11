package dhttp

import (
	"bytes"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

// ErrEmptyUpload 上传文件路径为空。
var ErrEmptyUpload = errors.New("上传文件路径为空")

// FormFile multipart 中的单个文件项。
type FormFile struct {
	Field    string // 表单字段名
	Path     string // 本地文件路径
	FileName string // 上传后显示的文件名；空则取 Path 的文件名
}

// Form 用于构造 multipart/form-data 请求体（文件上传）。
type Form struct {
	Fields map[string]string // 普通文本字段
	Files  []FormFile        // 文件字段
}

// NewForm 创建空表单。
func NewForm() *Form {
	return &Form{Fields: make(map[string]string)}
}

// Set 设置普通文本字段，返回自身便于链式调用。
func (f *Form) Set(field, value string) *Form {
	if f.Fields == nil {
		f.Fields = make(map[string]string)
	}
	f.Fields[field] = value
	return f
}

// AddFile 添加文件字段，上传名默认取路径中的文件名。
func (f *Form) AddFile(field, path string) *Form {
	f.Files = append(f.Files, FormFile{Field: field, Path: path})
	return f
}

// AddFileAs 添加文件字段并指定上传名。
func (f *Form) AddFileAs(field, path, fileName string) *Form {
	f.Files = append(f.Files, FormFile{Field: field, Path: path, FileName: fileName})
	return f
}

// encode 生成 multipart 请求体与 Content-Type。
func (f *Form) encode() ([]byte, string, error) {
	buf := &bytes.Buffer{}
	writer := multipart.NewWriter(buf)
	for key, value := range f.Fields {
		if err := writer.WriteField(key, value); err != nil {
			return nil, "", err
		}
	}
	for _, file := range f.Files {
		if strings.TrimSpace(file.Path) == "" {
			return nil, "", ErrEmptyUpload
		}
		name := file.FileName
		if name == "" {
			name = filepath.Base(file.Path)
		}
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition",
			`form-data; name="`+escapeQuotes(file.Field)+`"; filename="`+escapeQuotes(name)+`"`)
		header.Set("Content-Type", "application/octet-stream")
		part, err := writer.CreatePart(header)
		if err != nil {
			return nil, "", err
		}
		content, err := os.ReadFile(file.Path)
		if err != nil {
			return nil, "", err
		}
		if _, err = part.Write(content); err != nil {
			return nil, "", err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, "", err
	}
	return buf.Bytes(), writer.FormDataContentType(), nil
}

// escapeQuotes 转义文件名中的引号与反斜杠。
func escapeQuotes(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	return strings.ReplaceAll(value, `"`, `\"`)
}

// encodeData 把 SendOptions.Data 编码为请求体与 Content-Type。
//   - nil / 空串：无 body
//   - []byte / string：原样
//   - url.Values / map[string]string：application/x-www-form-urlencoded
//   - *Form / Form：multipart/form-data（支持文件）
//   - 其他（map[string]any、struct、slice）：JSON
func encodeData(data any) ([]byte, string, error) {
	if data == nil {
		return nil, "", nil
	}
	switch v := data.(type) {
	case []byte:
		return v, "", nil
	case string:
		if v == "" {
			return nil, "", nil
		}
		return []byte(v), "", nil
	case map[string]string:
		values := url.Values{}
		for k, oneItem := range v {
			values.Set(k, oneItem)
		}
		return []byte(values.Encode()), "application/x-www-form-urlencoded", nil
	case url.Values:
		return []byte(v.Encode()), "application/x-www-form-urlencoded", nil
	case *Form:
		if v == nil {
			return nil, "", nil
		}
		return v.encode()
	case Form:
		return v.encode()
	default:
		payload, err := json.Marshal(v)
		if err != nil {
			return nil, "", errors.New("不支持的data类型")
		}
		return payload, "application/json; charset=utf-8", nil
	}
}
