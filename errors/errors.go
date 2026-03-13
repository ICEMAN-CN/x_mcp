package errors

import "errors"

var (
	// ErrNotLoggedIn 未登录错误
	ErrNotLoggedIn = errors.New("not logged in")
	// ErrLoginFailed 登录失败
	ErrLoginFailed = errors.New("login failed")
	// ErrBrowserError 浏览器错误
	ErrBrowserError = errors.New("browser error")
	// ErrTimeout 超时错误
	ErrTimeout = errors.New("operation timeout")
)
