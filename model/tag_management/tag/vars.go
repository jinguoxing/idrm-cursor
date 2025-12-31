package tag

import "errors"

var (
	// ErrNotFound 标签不存在
	ErrNotFound = errors.New("tag not found")

	// ErrNameExists 标签名称已存在
	ErrNameExists = errors.New("tag name already exists")

	// ErrTagInUse 标签正在使用中，无法删除
	ErrTagInUse = errors.New("tag is in use and cannot be deleted")
)
