package resourcetag

import "errors"

var (
	// ErrNotFound 资源标签关联不存在
	ErrNotFound = errors.New("resource tag not found")

	// ErrAlreadyExists 资源标签关联已存在
	ErrAlreadyExists = errors.New("resource tag already exists")
)

