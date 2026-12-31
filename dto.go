package mago

type AbstractDTO struct {
	UID       uint   `json:"userId,omitempty" query:"__uid__"`
	RequestId string `json:"requestId,omitempty" query:"X-Request-ID"`
}

// BindErr 把绑定失败转成统一的参数错误，配合 AbstractAdapter.Rsp 直接回错误响应。
func (a AbstractDTO) BindErr() error {
	return NewError(ErrInvalidParams).WithMsg("请检查请求json格式、字段类型是否正确")
}
