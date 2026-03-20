package kauth

import "fmt"

// LoginRequest 登录请求参数
type LoginRequest struct {
	KaPwd        string `json:"kaPwd"`        // 卡密
	DeviceId     string `json:"deviceId"`     // 设备ID
	PlatformType string `json:"platformType"` // 平台类型
}

// LoginResponse 登录响应数据
type LoginResponse struct {
	UserId       string `json:"userId"`       // 用户ID
	NickName     string `json:"nickName"`     // 昵称
	Token        string `json:"token"`        // 登录Token
	PongInterval string `json:"pongInterval"` // 心跳间隔(毫秒)
}

// UserInfoResponse 用户信息响应数据
type UserInfoResponse struct {
	UserId           string `json:"userId"`           // 用户ID
	ServerExpireTime string `json:"serverExpireTime"` // 服务端过期时间
	ServerRemainNum  int64  `json:"serverRemainNum"`  // 剩余次数
	ServerType       string `json:"serverType"`       // 计费类型: time(时间), ci(次数)
	Trial            bool   `json:"trial"`            // 是否试用
}

// FunctionParam 函数参数
type FunctionParam struct {
	ParamName  string `json:"paramName"`
	ParamValue string `json:"paramValue"`
}

// FunctionRequest 调用函数请求参数
type FunctionRequest struct {
	FunctionName   string          `json:"functionName"`
	FunctionParams []FunctionParam `json:"functionParams"`
}

// FunctionResponse 调用函数响应数据
// 注意：如果函数返回的是复杂结构，这里可以定义为 map[string]interface{} 或具体结构体
type FunctionResponse map[string]interface{}

// UnbindDeviceRequest 解绑设备请求参数
type UnbindDeviceRequest struct {
	LoginName   string `json:"loginName"`             // 用户名
	Password    string `json:"password"`              // 密码
	CaptchaCode string `json:"captchaCode,omitempty"` // 验证码(可选)
	CaptchaUuid string `json:"captchaUuid,omitempty"` // 验证码UUID(可选)
	DeviceId    string `json:"deviceId"`              // 设备ID
}

// EmptyResponse 空响应数据(用于data为null的接口)
type EmptyResponse struct{}

// MqttServerDetailRequest MQTT服务详情请求
type MqttServerDetailRequest struct {
	Id string `json:"id"`
}

// MqttServerDetailResponse MQTT服务详情响应
type MqttServerDetailResponse struct {
	Id                string `json:"id"`
	MerchantId        string `json:"merchantId"`
	ServiceName       string `json:"serviceName"`
	BrokerHost        string `json:"brokerHost"`
	BrokerPort        int    `json:"brokerPort"`
	BrokerWsPort      int    `json:"brokerWsPort"`
	Username          string `json:"username"`
	Password          string `json:"password"`
	KeepAlive         int    `json:"keepAlive"`
	CleanSession      bool   `json:"cleanSession"`
	AutoReconnect     bool   `json:"autoReconnect"`
	ReconnectInterval int    `json:"reconnectInterval"`
	Qos               int    `json:"qos"`
	RetainFlag        bool   `json:"retainFlag"`
	EnableSsl         bool   `json:"enableSsl"`
	IsDefault         bool   `json:"isDefault"`
	Remark            string `json:"remark"`
	CreateTime        string `json:"createTime"`
	UpdateTime        string `json:"updateTime"`
}

// ApiError API错误
type ApiError struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func (e *ApiError) Error() string {
	return fmt.Sprintf("请求失败(%d): %s", e.Code, e.Msg)
}
