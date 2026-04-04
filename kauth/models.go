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

// ==================== 用户认证模块 ====================

// CaptchaRequest 获取验证码请求
type CaptchaRequest struct {
	CaptchaUuid string `json:"captchaUuid"` // 验证码UUID
}

// CaptchaResponse 获取验证码响应
type CaptchaResponse struct {
	CaptchaUuid   string `json:"captchaUuid"`   // 验证码UUID
	CaptchaBase64 string `json:"captchaBase64"` // 验证码图片(Base64)
}

// PwdLoginRequest 密码登录请求
type PwdLoginRequest struct {
	LoginName    string `json:"loginName"`    // 用户名
	Password     string `json:"password"`     // 密码
	CaptchaCode  string `json:"captchaCode"`  // 验证码
	CaptchaUuid  string `json:"captchaUuid"`  // 验证码UUID
	DeviceId     string `json:"deviceId"`     // 设备ID
	PlatformType string `json:"platformType"` // 平台类型
}

// TrialLoginReq 试用登录请求
type TrialLoginReq struct {
	DeviceId     string `json:"deviceId"`     // 设备ID
	PlatformType string `json:"platformType"` // 平台类型
}

// RegisterRequest 用户注册请求
type RegisterRequest struct {
	LoginName   string `json:"loginName"`   // 用户名
	Password    string `json:"password"`    // 密码
	Email       string `json:"email"`       // 邮箱(可选)
	Phone       string `json:"phone"`       // 手机号(可选)
	CaptchaCode string `json:"captchaCode"` // 验证码
	CaptchaUuid string `json:"captchaUuid"` // 验证码UUID
}

// RegisterResponse 用户注册响应
type RegisterResponse struct {
	UserId   string `json:"userId"`   // 用户ID
	NickName string `json:"nickName"` // 昵称
	Token    string `json:"token"`    // 登录Token
}

// RechargeRequest 账号充值请求
type RechargeRequest struct {
	Amount    int64  `json:"amount"`    // 充值金额(单位：分)
	PayMethod string `json:"payMethod"` // 支付方式
}

// KaRechargeKaReq 以卡充卡请求
type KaRechargeKaReq struct {
	RechargeKaPwd string `json:"rechargeKaPwd"` // 充值卡密
}

// ResetPwdRequest 修改密码请求
type ResetPwdRequest struct {
	OldPassword string `json:"oldPassword"` // 旧密码
	NewPassword string `json:"newPassword"` // 新密码
}

// UnbindDeviceKaPwdRequest 卡密解绑设备请求
type UnbindDeviceKaPwdRequest struct {
	KaPwd    string `json:"kaPwd"`    // 卡密
	DeviceId string `json:"deviceId"` // 设备ID
}

// ==================== 配置管理模块 ====================

// UpdateCustomConfigReq 更新配置请求
type UpdateCustomConfigReq struct {
	ConfigKey   string `json:"configKey"`   // 配置键
	ConfigValue string `json:"configValue"` // 配置值
}

// GetCustomConfigResp 获取配置响应
type GetCustomConfigResp struct {
	ConfigKey   string `json:"configKey"`   // 配置键
	ConfigValue string `json:"configValue"` // 配置值
}

// ==================== 程序管理模块 ====================

// ProgramDetailResponse 程序详情响应
type ProgramDetailResponse struct {
	ProgramId   int64  `json:"programId"`   // 程序ID
	ProgramName string `json:"programName"` // 程序名称
	Version     string `json:"version"`     // 版本
	Remark      string `json:"remark"`      // 备注
	CreateTime  string `json:"createTime"`  // 创建时间
	UpdateTime  string `json:"updateTime"`  // 更新时间
}

// ServerTimeResp 服务器时间响应
type ServerTimeResp struct {
	Time      int64  `json:"time"`      // 服务器时间戳(毫秒)
	TimeZone  string `json:"timeZone"`  // 时区
	Formatted string `json:"formatted"` // 格式化时间
}

// ==================== 脚本错误模块 ====================

// ConsumerProgramScriptErrorReportReq 脚本错误上报请求
type ConsumerProgramScriptErrorReportReq struct {
	ScriptName    string `json:"scriptName"`    // 脚本名称
	ErrorMessage  string `json:"errorMessage"`  // 错误信息
	ErrorStackStr string `json:"errorStackStr"` // 错误堆栈
	ErrorType     string `json:"errorType"`     // 错误类型
	DeviceId      string `json:"deviceId"`      // 设备ID
}

// ==================== 远程控制模块 ====================

// GetRemoteVarReq 获取远程变量/数据请求
type GetRemoteVarReq struct {
	VarName string `json:"varName"` // 变量名
}

// RemoteNormalVarResp 远程变量/数据响应
type RemoteNormalVarResp struct {
	VarName  string `json:"varName"`  // 变量名
	VarValue string `json:"varValue"` // 变量值
}

// RemoteDataAddReq 添加远程数据请求
type RemoteDataAddReq struct {
	Key   string `json:"key"`   // 数据键
	Value string `json:"value"` // 数据值
	TTL   int64  `json:"ttl"`   // 过期时间(单位：秒，可选)
}

// RemoteDataUpdateReq 更新远程数据请求
type RemoteDataUpdateReq struct {
	Key   string `json:"key"`   // 数据键
	Value string `json:"value"` // 数据值
	TTL   int64  `json:"ttl"`   // 过期时间(单位：秒，可选)
}

// RemoteDataDeleteReq 删除远程数据请求
type RemoteDataDeleteReq struct {
	Key string `json:"key"` // 数据键
}

// CallFunctionReq 调用函数请求(新模型)
type CallFunctionReq struct {
	FunctionName   string                 `json:"functionName"`   // 函数名
	FunctionParams map[string]interface{} `json:"functionParams"` // 函数参数
}

// CallFunctionResp 调用函数响应
type CallFunctionResp map[string]interface{}

// GetNewestScriptReq 获取最新脚本请求
type GetNewestScriptReq struct {
	ScriptName string `json:"scriptName"` // 脚本名称
}

// GetNewestScriptResp 获取最新脚本响应
type GetNewestScriptResp struct {
	ScriptId   string `json:"scriptId"`   // 脚本ID
	ScriptName string `json:"scriptName"` // 脚本名称
	Version    string `json:"version"`    // 版本
	Content    string `json:"content"`    // 脚本内容
	UpdateTime string `json:"updateTime"` // 更新时间
	Md5        string `json:"md5"`        // 脚本MD5值
}

// ScriptDownloadReq 脚本下载请求
type ScriptDownloadReq struct {
	ScriptName string `json:"scriptName"` // 脚本名称
	Version    string `json:"version"`    // 版本(可选,不填则下载最新)
}

// RemoteScriptDownloadResp 脚本下载响应
type RemoteScriptDownloadResp struct {
	ScriptId   string `json:"scriptId"`   // 脚本ID
	ScriptName string `json:"scriptName"` // 脚本名称
	Version    string `json:"version"`    // 版本
	Content    string `json:"content"`    // 脚本内容(加密后)
	UpdateTime string `json:"updateTime"` // 更新时间
	Md5        string `json:"md5"`        // 脚本MD5值
}
