package mago

import (
	"github.com/cloudwego/hertz/pkg/app"
)

type AbstractAdapter struct {
}

// Deprecated: use Rsp instead
func (a AbstractAdapter) Response(ctx *app.RequestContext, vo interface{}) {
	resp := NewResponse(ctx)
	if vo == nil {
		resp.Success(nil)
		return
	}

	resVO, ok := vo.(ViewObjectTemplate)
	if !ok {
		resp.Success(vo)
		return
	}

	err := resVO.Error()
	if err != nil {
		resp.FailureError(err)
		return
	}
	if resVO.Zero() {
		resp.Success(nil)
		return
	}
	resp.Success(resVO.Body())
}

func (a AbstractAdapter) Rsp(ctx *app.RequestContext, vo interface{}, err error) {
	resp := NewResponse(ctx)
	if err == nil {
		resp.Success(vo)
		return
	}

	resp.FailureErrorData(err, vo)
}

func (a AbstractAdapter) BindAndValidate(ctx *app.RequestContext, v any) Error {
	if err := ctx.BindAndValidate(v); err != nil {
		return NewError(ErrInvalidParams).WithMsg(err.Error())
	}
	return nil
}
