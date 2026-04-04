package kauth

import (
	"crypto/rand"
	"fmt"
)

// GenerateUUID 生成 UUID v4
func GenerateUUID() string {
	uuid := make([]byte, 16)
	rand.Read(uuid)

	// 设置版本号 (4) 和变体位 (10xx)
	uuid[6] = (uuid[6] & 0x0f) | 0x40 // 版本4
	uuid[8] = (uuid[8] & 0x3f) | 0x80 // 变体10xx

	return formatUUID(uuid)
}

// formatUUID 将字节数组格式化为标准 UUID 字符串
func formatUUID(uuid []byte) string {
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		uuid[0:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:16])
}

// ==================== 用户认证模块 ====================

// GetCaptcha 获取图形验证码
func (api *KauthApi) GetCaptcha(req CaptchaRequest) (*CaptchaResponse, *Response, error) {
	return Request[CaptchaResponse](api, "/api/consumer/user/captcha", req)
}

// PwdLogin 用户密码登录
func (api *KauthApi) PwdLogin(req PwdLoginRequest) (*LoginResponse, *Response, error) {
	data, resp, err := Request[LoginResponse](api, "/api/consumer/user/pwdlogin", req)
	if err != nil {
		return nil, resp, err
	}

	// 登录成功，保存 Token
	if data != nil && data.Token != "" {
		api.SetToken(data.Token)
	}

	return data, resp, nil
}

// KaLogin 卡密登录
func (api *KauthApi) KaLogin(req LoginRequest) (*LoginResponse, *Response, error) {
	// 如果没有填写平台类型，默认使用 golang
	if req.PlatformType == "" {
		req.PlatformType = "golang"
	}
	data, resp, err := Request[LoginResponse](api, "/api/consumer/user/kaLogin", req)
	if err != nil {
		return nil, resp, err
	}

	// 登录成功，保存 Token
	if data != nil && data.Token != "" {
		api.SetToken(data.Token)
	}

	return data, resp, nil
}

// LoginOut 退出登录
func (api *KauthApi) LoginOut() (*Response, error) {
	_, resp, err := Request[EmptyResponse](api, "/api/consumer/user/loginOut", nil)
	if err != nil {
		return resp, err
	}
	// 退出成功，清除 Token
	if resp.Code == 200 {
		api.SetToken("")
	}
	return resp, nil
}

// TrialLogin 试用登录
func (api *KauthApi) TrialLogin(req TrialLoginReq) (*LoginResponse, *Response, error) {
	data, resp, err := Request[LoginResponse](api, "/api/consumer/user/trialLogin", req)
	if err != nil {
		return nil, resp, err
	}

	// 登录成功，保存 Token
	if data != nil && data.Token != "" {
		api.SetToken(data.Token)
	}

	return data, resp, nil
}

// Register 用户注册
func (api *KauthApi) Register(req RegisterRequest) (*RegisterResponse, *Response, error) {
	data, resp, err := Request[RegisterResponse](api, "/api/consumer/user/register", req)
	if err != nil {
		return nil, resp, err
	}

	return data, resp, nil
}

// Recharge 账号充值
func (api *KauthApi) Recharge(req RechargeRequest) (*Response, error) {
	_, resp, err := Request[EmptyResponse](api, "/api/consumer/user/recharge", req)
	return resp, err
}

// RechargeKa 以卡充卡
func (api *KauthApi) RechargeKa(req KaRechargeKaReq) (*Response, error) {
	_, resp, err := Request[EmptyResponse](api, "/api/consumer/user/rechargeKa", req)
	return resp, err
}

// ChangePassword 修改密码
func (api *KauthApi) ChangePassword(req ResetPwdRequest) (*Response, error) {
	_, resp, err := Request[EmptyResponse](api, "/api/consumer/user/changePassword", req)
	return resp, err
}

// UnbindDevice 解绑设备(账户体系)
func (api *KauthApi) UnbindDevice(req UnbindDeviceRequest) (*Response, error) {
	_, resp, err := Request[EmptyResponse](api, "/api/consumer/user/unbindDevice", req)
	return resp, err
}

// UnbindDeviceKaPwd 未登录状态下，卡密解绑设备
func (api *KauthApi) UnbindDeviceKaPwd(req UnbindDeviceKaPwdRequest) (*Response, error) {
	_, resp, err := Request[EmptyResponse](api, "/api/consumer/user/unbindDeviceKaPwd", req)
	return resp, err
}

// GetUserInfo 获取用户信息
func (api *KauthApi) GetUserInfo() (*UserInfoResponse, *Response, error) {
	// 接口无需参数，传 nil 即可，底层会自动处理
	return Request[UserInfoResponse](api, "/api/consumer/user/userInfo", nil)
}

// Pong 心跳保活
func (api *KauthApi) Pong() (*Response, error) {
	_, resp, err := Request[EmptyResponse](api, "/api/consumer/user/pong", nil)
	return resp, err
}

// ==================== 配置管理模块 ====================

// UpdateUserConfig 更新用户配置
func (api *KauthApi) UpdateUserConfig(req UpdateCustomConfigReq) (*Response, error) {
	_, resp, err := Request[EmptyResponse](api, "/api/consumer/custom/config/updateUserConfig", req)
	return resp, err
}

// GetUserConfig 获取用户配置
func (api *KauthApi) GetUserConfig() (*GetCustomConfigResp, *Response, error) {
	return Request[GetCustomConfigResp](api, "/api/consumer/custom/config/getUserConfig", nil)
}

// UpdateKaConfig 更新卡密配置
func (api *KauthApi) UpdateKaConfig(req UpdateCustomConfigReq) (*Response, error) {
	_, resp, err := Request[EmptyResponse](api, "/api/consumer/custom/config/updateKaConfig", req)
	return resp, err
}

// GetKaConfig 获取卡密配置
func (api *KauthApi) GetKaConfig() (*GetCustomConfigResp, *Response, error) {
	return Request[GetCustomConfigResp](api, "/api/consumer/custom/config/getKaConfig", nil)
}

// ==================== 程序管理模块 ====================

// GetProgramDetail 获取程序详情
func (api *KauthApi) GetProgramDetail() (*ProgramDetailResponse, *Response, error) {
	return Request[ProgramDetailResponse](api, "/api/consumer/program/detail", nil)
}

// GetServerTime 获取服务器时间
func (api *KauthApi) GetServerTime() (*ServerTimeResp, *Response, error) {
	return Request[ServerTimeResp](api, "/api/consumer/program/serverTime", nil)
}

// ==================== 脚本错误模块 ====================

// ReportScriptError 报告脚本错误
func (api *KauthApi) ReportScriptError(req ConsumerProgramScriptErrorReportReq) (*Response, error) {
	_, resp, err := Request[EmptyResponse](api, "/api/consumer/scripterror/report", req)
	return resp, err
}

// ==================== 设备管理模块 ====================

// CardUnBindDevice 卡密解绑设备(设备管理模块)
func (api *KauthApi) CardUnBindDevice() (*Response, error) {
	_, resp, err := Request[EmptyResponse](api, "/api/consumer/device/cardUnBindDevice", nil)
	return resp, err
}

// ==================== 远程控制模块 ====================

// GetRemoteVar 获取远程变量
func (api *KauthApi) GetRemoteVar(req GetRemoteVarReq) (*RemoteNormalVarResp, *Response, error) {
	return Request[RemoteNormalVarResp](api, "/api/consumer/remote/getRemoteVar", req)
}

// GetRemoteData 获取远程数据
func (api *KauthApi) GetRemoteData(req GetRemoteVarReq) (*RemoteNormalVarResp, *Response, error) {
	return Request[RemoteNormalVarResp](api, "/api/consumer/remote/getRemoteData", req)
}

// AddRemoteData 添加远程数据
func (api *KauthApi) AddRemoteData(req RemoteDataAddReq) (*Response, error) {
	_, resp, err := Request[EmptyResponse](api, "/api/consumer/remote/addRemoteData", req)
	return resp, err
}

// UpdateRemoteData 更新远程数据
func (api *KauthApi) UpdateRemoteData(req RemoteDataUpdateReq) (*Response, error) {
	_, resp, err := Request[EmptyResponse](api, "/api/consumer/remote/updateRemoteData", req)
	return resp, err
}

// DeleteRemoteData 删除远程数据
func (api *KauthApi) DeleteRemoteData(req RemoteDataDeleteReq) (*Response, error) {
	_, resp, err := Request[EmptyResponse](api, "/api/consumer/remote/deleteRemoteData", req)
	return resp, err
}

// CallFunction 调用远程函数
func (api *KauthApi) CallFunction(req CallFunctionReq) (*CallFunctionResp, *Response, error) {
	return Request[CallFunctionResp](api, "/api/consumer/remote/callFunction", req)
}

// GetNewestScript 获取最新脚本
func (api *KauthApi) GetNewestScript(req GetNewestScriptReq) (*GetNewestScriptResp, *Response, error) {
	return Request[GetNewestScriptResp](api, "/api/consumer/remote/getNewestScript", req)
}

// ScriptDownloadV2 脚本下载V2
func (api *KauthApi) ScriptDownloadV2(req ScriptDownloadReq) (*RemoteScriptDownloadResp, *Response, error) {
	return Request[RemoteScriptDownloadResp](api, "/api/consumer/remote/getScriptDownloadv2", req)
}

// GetMqttServerDetail 获取MQTT服务详情
func (api *KauthApi) GetMqttServerDetail(req MqttServerDetailRequest) (*MqttServerDetailResponse, *Response, error) {
	return Request[MqttServerDetailResponse](api, "/api/consumer/cloud/monitor/serverDetail", req)
}
