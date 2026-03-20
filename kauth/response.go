package kauth

// Response 服务器响应结构
type Response struct {
	Code     int         `json:"code"`     // 状态码
	Msg      string      `json:"msg"`      // 消息
	Data     interface{} `json:"data"`     // 数据
	TraceId  string      `json:"traceId"`  // 追踪ID
	Elapse   string      `json:"elapse"`   // 耗时
	RespTime string      `json:"respTime"` // 响应时间
}
