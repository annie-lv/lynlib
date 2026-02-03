package aqmysql

import "errors"

var (
	// ErrNotWithContext 必须使用context
	ErrNotWithContext = errors.New("must withcontext")

	// ErrConnectionFailed 连接失败
	ErrConnectionFailed = errors.New("mysql connection failed")
)
