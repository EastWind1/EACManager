package errs

import (
	"backend-go/pkg/logger"
	"bytes"
	"errors"
	"fmt"
	"runtime"
)

func GetStack(cause error) []byte {
	if cause != nil {
		if se, ok := errors.AsType[StackError](cause); ok && len(se.Stack()) > 0 {
			return se.Stack()
		}
	} else if !logger.IsDebugEnabled() {
		return nil
	}

	// 跳过 GetStack + runtime.Callers 自身帧
	const skip = 3
	const depth = 8
	pc := make([]uintptr, depth)
	n := runtime.Callers(skip, pc)
	if n == 0 {
		return []byte("unknown")
	}

	frames := runtime.CallersFrames(pc[:n])
	var buf bytes.Buffer

	for frame, more := frames.Next(); more || frame.PC != 0; frame, more = frames.Next() {
		buf.WriteString(fmt.Sprintf("%s(", frame.Function))
		buf.WriteString(")\n")

		// 标准格式行：\t绝对路径/文件名:行号
		buf.WriteString(fmt.Sprintf("\t%s:%d \n",
			frame.File,
			frame.Line,
		))
	}
	return buf.Bytes()
}

type StackError interface {
	Error() string
	Stack() []byte
}

type BizError struct {
	msg   string
	err   error
	stack []byte
}

func (e *BizError) Error() string {
	if e.err != nil {
		return e.msg + ": " + e.err.Error()
	}
	return e.msg
}

func (e *BizError) Unwrap() error {
	return e.err
}

func (e *BizError) Stack() []byte {
	return e.stack
}

func NewBizError(message string, e ...error) *BizError {
	err := &BizError{}
	if message != "" {
		err.msg = message
	} else if len(e) > 0 && e[0] != nil {
		err.msg = e[0].Error()
	} else {
		err.msg = "业务异常"
	}

	if len(e) > 0 {
		err.err = e[0]
	}
	err.stack = GetStack(err.err)
	return err
}

// Wrap 保留已有业务异常，其余内部异常原样返回，不再伪装成业务异常。
func Wrap(err error) error {
	if err == nil {
		return nil
	}
	if bizErr, ok := errors.AsType[*BizError](err); ok {
		return bizErr
	}
	return err
}

// IsBusinessError 判断是否为未包装内部原因的纯业务异常（业务、鉴权、未认证）。
func IsBusinessError(err error) bool {
	if err == nil {
		return false
	}
	if bizErr, ok := errors.AsType[*BizError](err); ok {
		return bizErr.Unwrap() == nil
	}
	if authErr, ok := errors.AsType[*AuthError](err); ok {
		return authErr.Unwrap() == nil
	}
	if unauthErr, ok := errors.AsType[*UnauthError](err); ok {
		return unauthErr.Unwrap() == nil
	}
	return false
}

type FileOpError struct {
	msg   string
	err   error
	path  string
	stack []byte
}

func (e *FileOpError) Error() string {
	if e.err != nil {
		return fmt.Sprintf("%v : %v", e.msg, e.path)
	}
	return e.msg + ": " + e.path
}

func (e *FileOpError) ErrorWithoutPath() string {
	if e.err != nil {
		return fmt.Sprintf("%v : %v", e.msg, e.err.Error())
	}
	return e.msg
}

func (e *FileOpError) Unwrap() error {
	return e.err
}

func (e *FileOpError) Stack() []byte {
	return e.stack
}

func NewFileOpError(message string, path string, e ...error) *FileOpError {
	err := &FileOpError{path: path}
	if message != "" {
		err.msg = message
	} else if len(e) > 0 && e[0] != nil {
		err.msg = e[0].Error()
	} else {
		err.msg = "文件操作异常"
	}
	if len(e) > 0 {
		err.err = e[0]
	}
	err.stack = GetStack(err.err)
	return err
}
