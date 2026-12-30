package mago

import (
	"errors"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/cloudwego/hertz/pkg/common/utils"
)

// Response 统一响应格式
type Response interface {
	// Success 成功响应
	Success(data interface{})
	// Failure 错误响应-默认错误信息
	Failure(code ErrorCode)
	// FailureMsg 错误响应-自定义错误信息
	FailureMsg(code ErrorCode, msg string)
	// FailureError 错误响应-根据Error
	FailureError(err error)
	FailureErrorData(e error, data interface{})
}

type response struct {
	ctx *app.RequestContext
}

func NewResponse(ctx *app.RequestContext) Response {
	return &response{ctx}
}

// Success 成功响应
func (r *response) Success(data interface{}) {
	r.do(ErrNone, "", data)
}

// Failure 错误响应-默认错误信息
func (r *response) Failure(code ErrorCode) {
	r.do(code, "", nil)
}

// FailureMsg 错误响应-自定义错误信息
func (r *response) FailureMsg(code ErrorCode, msg string) {
	r.do(code, msg, nil)
}

// FailureError 错误响应-根据Error
func (r *response) FailureError(e error) {
	r.FailureErrorData(e, nil)
}

func (r *response) FailureErrorData(e error, data interface{}) {
	var err Error
	ok := errors.As(e, &err)
	if ok {
		r.do(err.Code(), err.Msg(), data)
		return
	}
	hlog.Error(e)
	r.do(ErrServerError, "", data)
}

func (r *response) do(code ErrorCode, msg string, data interface{}) {
	err := NewError(code)
	if msg != "" {
		err = err.WithMsg(msg)
	}

	if data == nil {
		data = make(map[string]interface{})
	}

	r.ctx.JSON(err.HttpCode(), utils.H{
		"code": int(err.Code()),
		"data": data,
		"msg":  err.Msg(),
	})
}
