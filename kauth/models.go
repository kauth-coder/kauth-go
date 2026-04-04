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
	UserID       string `json:"userId"`       // 用户ID
	NickName     string `json:"nickName"`     // 用户昵称
	Token        string `json:"token"`        // 登录令牌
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
	UUID string `json:"uuid"` // 客户端生成的UUID，用于标识验证码
}

// CaptchaResponse 获取验证码响应
type CaptchaResponse struct {
	CaptchaBase64 string `json:"captchaBase64"` // 验证码图片Base64编码
	UUID          string `json:"uuid"`          // 验证码唯一标识
}

// PwdLoginRequest 密码登录请求
type PwdLoginRequest struct {
	LoginName   string `json:"loginName"`   // 登录账号
	Password    string `json:"password"`    // 登录密码
	CaptchaCode string `json:"captchaCode"` // 图形验证码(可选)
	CaptchaUuid string `json:"captchaUuid"` // 图形验证码UUID(可选)
	DeviceId    string `json:"deviceId"`    // 设备ID
}

// TrialLoginReq 试用登录请求
type TrialLoginReq struct {
	DeviceId string `json:"deviceId"` // 设备ID
}

// RegisterRequest 用户注册请求
type RegisterRequest struct {
	LoginName   string `json:"loginName"`   // 登录账号，4-20位字母、数字或下划线
	Password    string `json:"password"`    // 登录密码，6-20位字母、数字或特殊字符
	KaPassword  string `json:"kaPassword"`  // 卡密
	CaptchaCode string `json:"captchaCode"` // 图形验证码(可选)
	CaptchaUuid string `json:"captchaUuid"` // 图形验证码UUID(可选)
	NickName    string `json:"nickName"`    // 用户昵称
	DeviceId    string `json:"deviceId"`    // 设备ID
}

// RegisterResponse 用户注册响应
type RegisterResponse struct {
	UserID    int64  `json:"userId"`    // 新注册用户的唇一标识
	NickName  string `json:"nickName"`  // 用户昵称
	LoginName string `json:"loginName"` // 用户登录账号
}

// RechargeRequest 账号充值请求
type RechargeRequest struct {
	LoginName   string `json:"loginName"`   // 登录账号，4-20位字母、数字或下划线
	KaPassword  string `json:"kaPassword"`  // 充值卡密
	DeviceId    string `json:"deviceId"`    // 设备ID
	CaptchaCode string `json:"captchaCode"` // 图形验证码(可选)
	CaptchaUuid string `json:"captchaUuid"` // 图形验证码UUID(可选)
}

// KaRechargeKaReq 以卡充卡请求
type KaRechargeKaReq struct {
	CardPwd         string `json:"cardPwd"`         // 被充值的卡密
	RechargeCardPwd string `json:"rechargeCardPwd"` // 充值卡密
}

// ResetPwdRequest 修改密码请求
type ResetPwdRequest struct {
	LoginName       string `json:"loginName"`       // 登录账号，4-20位字母、数字或下划线
	OldPassword     string `json:"oldPassword"`     // 旧密码，6-20位字母、数字或特殊字符
	NewPassword     string `json:"newPassword"`     // 新密码，6-20位字母、数字或特殊字符
	ConfirmPassword string `json:"confirmPassword"` // 确认密码，6-20位字母、数字或特殊字符
	CaptchaCode     string `json:"captchaCode"`     // 图形验证码(可选)
	CaptchaUuid     string `json:"captchaUuid"`     // 图形验证码UUID(可选)
}

// UnbindDeviceKaPwdRequest 卡密解绑设备请求
type UnbindDeviceKaPwdRequest struct {
	KaPwd    string `json:"kaPwd"`    // 卡密
	DeviceId string `json:"deviceId"` // 设备ID
}

// ==================== 配置管理模块 ====================

// UpdateCustomConfigReq 更新配置请求
type UpdateCustomConfigReq struct {
	Config string `json:"config"` // 自定义配置内容
}

// GetCustomConfigResp 获取配置响应
type GetCustomConfigResp struct {
	Config string `json:"config"` // 自定义配置内容
}

// ==================== 程序管理模块 ====================

// ProgramDetailResponse 程序详情响应
type ProgramDetailResponse struct {
	ProgramId          int64                `json:"programId"`          // 程序唯一标识
	Name               string               `json:"name"`               // 程序名称
	ForceUpdateDict    bool                 `json:"forceUpdateDict"`    // 是否开启强制更新
	Status             string               `json:"status"`             // 程序状态
	EnableRegisterDict bool                 `json:"enableRegisterDict"` // 是否开启用户注册
	Notice             string               `json:"notice"`             // 程序公告内容
	CurrentVersion     *ProgrameVersionInfo `json:"currentVersion"`     // 当前版本详细信慰
}

// ProgrameVersionInfo 程序版本信息
type ProgrameVersionInfo struct {
	VersionNo      int    `json:"versionNo"`      // 版本号
	VersionName    string `json:"versionName"`    // 版本名称
	VersionDesc    string `json:"versionDesc"`    // 版本描述
	VersionDownUrl string `json:"versionDownUrl"` // 版本下载链接
}

// ServerTimeResp 服务器时间响应
type ServerTimeResp struct {
	ServerTimeStr  string `json:"serverTimeStr"`  // 服务器时间字符串格式 yyyy-MM-dd HH:mm:ss
	ServerTimeMill int64  `json:"serverTimeMill"` // 服务器时间戳（毫秒）
	ServerTimeSec  int64  `json:"serverTimeSec"`  // 服务器时间戳（秒）
}

// ==================== 脚本错误模块 ====================

// ConsumerProgramScriptErrorReportReq 脚本错误上报请求
type ConsumerProgramScriptErrorReportReq struct {
	ScriptName   string `json:"scriptName"`   // 脚本名称
	ErrorMessage string `json:"errorMessage"` // 错误信息
	StackTrace   string `json:"stackTrace"`   // 堪栈信息
	Line         int    `json:"line"`         // 出错行号
	OS           string `json:"os"`           // 操作系统
	OSVersion    string `json:"osVersion"`    // 系统版本
	DeviceId     string `json:"deviceId"`     // 设备ID
}

// ==================== 远程控制模块 ====================

// GetRemoteVarReq 获取远程变量/数据请求
type GetRemoteVarReq struct {
	Key string `json:"key"` // 变量或数据的键名
}

// RemoteNormalVarResp 远程变量/数据响应
type RemoteNormalVarResp struct {
	Value string `json:"value"` // 变量或数据的值
}

// RemoteDataAddReq 添加远程数据请求
type RemoteDataAddReq struct {
	Key   string `json:"key"`   // 数据键名，最大长偆32
	Value string `json:"value"` // 数据值，最大长度255
}

// RemoteDataUpdateReq 更新远程数据请求
type RemoteDataUpdateReq struct {
	Key   string `json:"key"`   // 数据键名，最大长偆32
	Value string `json:"value"` // 新的数据值，最大长度255
}

// RemoteDataDeleteReq 删除远程数据请求
type RemoteDataDeleteReq struct {
	Key string `json:"key"` // 数据键
}

// CallFunctionReq 调用函数请求
type CallFunctionReq struct {
	FunctionName   string                  `json:"functionName"`   // 函数名称
	FunctionParams []CallFunctionParamsReq `json:"functionParams"` // 函数参数列表
}

// CallFunctionParamsReq 函数参数
type CallFunctionParamsReq struct {
	ParamName  string `json:"paramName"`  // 参数名称
	ParamValue string `json:"paramValue"` // 参数值
}

// CallFunctionResp 调用函数响应
type CallFunctionResp struct {
	Result string `json:"result"` // 函数执行结果
}

// GetNewestScriptReq 获取最新脚本请求
type GetNewestScriptReq struct {
	ScriptName string `json:"scriptName"` // 脚本名称
}

// GetNewestScriptResp 获取最新脚本响应
type GetNewestScriptResp struct {
	ScriptName         string `json:"scriptName"`         // 脚本名称
	VersionNumber      string `json:"versionNumber"`      // 版本号
	VersionDescription string `json:"versionDescription"` // 版本说明
	ScriptType         string `json:"scriptType"`         // 脚本类型 TEXT-文本脚本，BINARY-二进制文件
	ScriptReleaseTime  string `json:"scriptReleaseTime"`  // 脚本发布时间（年-月-日 时:分:秒）
}

// ScriptDownloadReq 脚本下载请求
type ScriptDownloadReq struct {
	ScriptName    string `json:"scriptName"`    // 脚本名称
	VersionNumber string `json:"versionNumber"` // 版本号
}

// RemoteScriptDownloadResp 脚本下载响应
type RemoteScriptDownloadResp struct {
	DownloadUrl string `json:"downloadUrl"` // 脚本的临时下载地址
}
