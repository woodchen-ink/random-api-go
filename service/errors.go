package service

import (
	"errors"
	"strings"
)

// ErrorKind 服务层错误分类, 由 handler 映射为对外业务码
type ErrorKind int

const (
	KindInvalid ErrorKind = iota + 1
	KindNotFound
	KindConflict
	KindUpstream
)

// Error 服务层可预期错误; Msg 是对外的英文短语, Reason 只进日志
type Error struct {
	Kind   ErrorKind
	Msg    string
	Reason string
}

func (e *Error) Error() string {
	if e.Reason != "" {
		return e.Msg + ": " + e.Reason
	}
	return e.Msg
}

func invalid(msg string) error  { return &Error{Kind: KindInvalid, Msg: msg} }
func notFound(msg string) error { return &Error{Kind: KindNotFound, Msg: msg} }
func conflict(msg string) error { return &Error{Kind: KindConflict, Msg: msg} }
func upstream(reason string) error {
	return &Error{Kind: KindUpstream, Msg: "upstream data source failed", Reason: reason}
}

// AsError 取出服务层错误; 其它错误 (数据库等) 返回 nil
func AsError(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return nil
}

// writeErr 唯一约束冲突转为 409, 其它原样返回
func writeErr(err error, conflictMsg string) error {
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return conflict(conflictMsg)
	}
	return err
}
