package main

import (
	"fmt"

	"github.com/kauth-coder/kauth-go/kauth"
)

var client *kauth.KauthApi

func init() {
	config := kauth.Config{
		ApiDomain:         "https://api.kauth.cn",
		ProgramId:         1959821336266936321,
		ProgramSecret:     "F77VzI7UWAElpWrz",
		MerchantPublicKey: "MIGfMA0GCSqGSIb3DQEBAQUAA4GNADCBiQKBgQCIpy3ae27yDJOUd5rW/S6tUbAmt/AqJm+VPonT9WJn5VME4FkYJUwdBmIWpzANVQmU+7CA3wv5eVFIOW0xMv9EyoFWDRR24Jt/hgDsZQtUPMaZPivKWxx2S4n4SJWWrGdIRkdC3+fmxrEri1qYicq8PO7mDIrwPR2I0USoKKOFMwIDAQAB",
	}
	client = kauth.NewKauthApi(config, kauth.SignTypeRSA)
}

func main() {
	fmt.Println("==================== 用户认证模块 ====================")
	// 获取验证码
	//testGetCaptcha()

	// 试用登录
	//testTrialLogin()
	//
	// 密码登录
	//testPwdLogin()
	//
	// 卡密登录
	//testKaLogin()
	//
	// 获取用户信息
	//testGetUserInfo()
	//
	// 修改密码
	//testChangePassword()
	//
	// 以卡充卡
	//testRechargeKa()
	//
	// 账号充值
	//testRecharge()
	//
	// 卡密解绑设备
	//testUnbindDeviceKaPwd()
	//
	// 账密解绑设备
	//testUnbindDevice()
	//
	// 退出登录
	//testLoginOut()
	//
	//fmt.Println("==================== 配置管理模块 ====================")
	// 更新用户配置
	//testUpdateUserConfig()
	//
	// 更新卡密配置
	//testUpdateKaConfig()
	//
	//fmt.Println("==================== 程序管理模块 ====================")
	// 获取程序详情
	testGetProgramDetail()
	//
	//// 获取服务器时间
	//testGetServerTime()
	//
	//fmt.Println("==================== 远程控制模块 ====================")
	//// 获取远程变量
	//testGetRemoteVar()
	//
	//// 获取远程数据
	//testGetRemoteData()
	//
	//// 添加远程数据
	//testAddRemoteData()
	//
	//// 更新远程数据
	//testUpdateRemoteData()
	//
	//// 删除远程数据
	//testDeleteRemoteData()
	//
	//// 调用远程函数
	//testCallFunction()
	//
	//// 获取最新脚本
	//testGetNewestScript()
	//
	//// 脚本下载V2
	//testScriptDownloadV2()
	//
	//// 获取MQTT服务详情
	//testGetMqttServerDetail()
	//
	//fmt.Println("==================== 脚本错误模块 ====================")
	//// 报告脚本错误
	//testReportScriptError()
	//
	//fmt.Println("==================== 设备管理模块 ====================")
	//// 卡密解绑设备(设备管理)
	//testCardUnBindDevice()
}

// ==================== 用户认证模块 ====================

// testGetCaptcha 获取图形验证码
func testGetCaptcha() {
	fmt.Println(">>> 开始测试获取图形验证码...")
	captchaReq := kauth.CaptchaRequest{
		UUID: kauth.GenerateUUID(),
	}

	resp, _, err := client.GetCaptcha(captchaReq)
	if err != nil {
		fmt.Printf("获取验证码失败: %v\n", err)
		return
	}
	fmt.Printf("获取验证码成功! UUID: %s\n图形验证码(base64):%s", resp.UUID, resp.CaptchaBase64)
	fmt.Println()
}

// testPwdLogin 密码登录
func testPwdLogin() {
	fmt.Println(">>> 开始测试密码登录...")
	loginReq := kauth.PwdLoginRequest{
		LoginName:   "user_1",
		Password:    "user_1",
		CaptchaCode: "",
		CaptchaUuid: "",
		DeviceId:    "device_12345", //当前设备 ID，开发者自行获取，因为 go 语言可能运行在不同的环境中，方法不一
	}

	loginResp, resp, err := client.PwdLogin(loginReq)
	if err != nil {
		fmt.Printf("登录失败: %v (Code: %d, Msg: %s)\n", err, resp.Code, resp.Msg)
		return
	}
	fmt.Printf("登录成功! 用户: %s(%s),  %s\n", loginResp.NickName, loginResp.UserID, resp.Msg)
	fmt.Println()
}

// testKaLogin 卡密登录
func testKaLogin() {
	fmt.Println(">>> 开始测试卡密登录...")
	loginReq := kauth.LoginRequest{
		KaPwd:    "14vg1itw",   // 卡密
		DeviceId: "device_133", // 设备ID，开发者自行获取，因为 go 语言运行的环境不同 方法不一
	}

	loginResp, resp, err := client.KaLogin(loginReq)
	if err != nil {
		fmt.Printf("登录失败: %v (Code: %d, Msg: %s)\n", err, resp.Code, resp.Msg)
		return
	}
	fmt.Printf("登录成功! 用户: %s(%s), Token: %s\n", loginResp.NickName, loginResp.UserID, resp.Msg)
	fmt.Println()
}

// testTrialLogin 试用登录
func testTrialLogin() {
	fmt.Println(">>> 开始测试试用登录...")
	trialReq := kauth.TrialLoginReq{
		//注意设备 ID 需要自己获取 ，因为可能会运行在不同的环境中、懒人、autogo 等等不同的平台 他们的规则都不一样
		DeviceId: "device_trial_6",
	}
	loginResp, resp, err := client.TrialLogin(trialReq)
	if err != nil {
		fmt.Printf("试用登录失败: %v (Code: %d, Msg: %s)\n", err, resp.Code, resp.Msg)
		return
	}
	fmt.Printf("试用登录成功! 用户: %s(%s)\n%s", loginResp.NickName, loginResp.UserID, resp.Msg)
	fmt.Println()
}

// testGetUserInfo 获取用户信息
func testGetUserInfo() {
	println("开始模拟登录")
	loginReq := kauth.LoginRequest{
		KaPwd:    "14vg1itw",   // 卡密
		DeviceId: "device_133", // 设备ID，开发者自行获取，因为 go 语言运行的环境不同 方法不一
	}
	_, resp, _ := client.KaLogin(loginReq)
	if resp.Code == 200 {
		fmt.Println(">>> 开始测试获取用户信息...")
		userInfo, _, err := client.GetUserInfo()
		if err != nil {
			fmt.Printf("获取用户信息失败: %v\n", err)
			return
		}
		fmt.Printf("用户信息: 用户ID=%s, 到期时间=%s, 剩余点数=%d, 类型=%s, 试用=%t\n",
			userInfo.UserId, userInfo.ServerExpireTime, userInfo.ServerRemainNum, userInfo.ServerType, userInfo.Trial)
		fmt.Println()
	}
}

// testChangePassword 修改密码
func testChangePassword() {
	fmt.Println(">>> 开始测试修改密码...")
	resetReq := kauth.ResetPwdRequest{
		LoginName:       "user_1",
		OldPassword:     "user_1",
		NewPassword:     "123456",
		ConfirmPassword: "123456",
		CaptchaCode:     "",
		CaptchaUuid:     "",
	}

	resp, err := client.ChangePassword(resetReq)
	if err != nil {
		fmt.Printf("修改密码失败: %v\n", err)
		return
	}
	fmt.Printf("修改密码成功! (Code: %d, Msg: %s)\n", resp.Code, resp.Msg)
	fmt.Println()
}

// testRechargeKa 以卡充卡
func testRechargeKa() {
	fmt.Println(">>> 开始测试以卡充卡...")
	rechargeReq := kauth.KaRechargeKaReq{
		CardPwd:         "14vg1itw",
		RechargeCardPwd: "8ucnl9vu",
	}

	resp, err := client.RechargeKa(rechargeReq)
	if err != nil {
		fmt.Printf("以卡充卡失败: %v\n", err)
		return
	}
	fmt.Printf("以卡充卡成功! (Code: %d, Msg: %s)\n", resp.Code, resp.Msg)
	fmt.Println()
}

// testRecharge 账号充值
func testRecharge() {
	fmt.Println(">>> 开始测试账号充值...")
	rechargeReq := kauth.RechargeRequest{
		LoginName:   "new_user_1",
		KaPassword:  "pqrq13fl",
		DeviceId:    "device_12345",
		CaptchaCode: "",
		CaptchaUuid: "",
	}

	resp, err := client.Recharge(rechargeReq)
	if err != nil {
		fmt.Printf("账号充值失败: %v\n", err)
		return
	}
	fmt.Printf("账号充值成功! (Code: %d, Msg: %s)\n", resp.Code, resp.Msg)
	fmt.Println()
}

// testUnbindDeviceKaPwd 卡密解绑设备
func testUnbindDeviceKaPwd() {
	fmt.Println(">>> 开始测试卡密解绑设备...")
	unbindReq := kauth.UnbindDeviceKaPwdRequest{
		KaPwd:    "14vg1itw",
		DeviceId: "device_133",
	}

	resp, err := client.UnbindDeviceKaPwd(unbindReq)
	if err != nil {
		fmt.Printf("卡密解绑设备失败: %v\n", err)
		return
	}
	fmt.Printf("卡密解绑设备成功! (Code: %d, Msg: %s)\n", resp.Code, resp.Msg)
	fmt.Println()
}

// testUnbindDevice 解绑设备
func testUnbindDevice() {
	fmt.Println(">>> 开始测试解绑设备...")
	unbindReq := kauth.UnbindDeviceRequest{
		LoginName:   "user_1",
		Password:    "123456",
		CaptchaCode: "",
		CaptchaUuid: "",
		DeviceId:    "device_12345",
	}

	resp, err := client.UnbindDevice(unbindReq)
	if err != nil {
		fmt.Printf("解绑设备失败: %v\n", err)
		return
	}
	fmt.Printf("解绑设备成功! (Code: %d, Msg: %s)\n", resp.Code, resp.Msg)
	fmt.Println()
}

// testLoginOut 退出登录
func testLoginOut() {
	fmt.Println(">>> 开始测试退出登录...")
	resp, err := client.LoginOut()
	if err != nil {
		fmt.Printf("退出登录失败: %v\n", err)
		return
	}
	fmt.Printf("退出登录成功! (Code: %d, Msg: %s)\n", resp.Code, resp.Msg)
	fmt.Println()
}

// ==================== 配置管理模块 ====================

// testUpdateUserConfig 更新用户配置
func testUpdateUserConfig() {
	testKaLogin() //先调用登录功能

	fmt.Println(">>> 开始测试更新用户配置...")
	updateReq := kauth.UpdateCustomConfigReq{
		Config: "dark", //修改用户配置为 dark
	}
	resp, err := client.UpdateUserConfig(updateReq)
	if err != nil {
		fmt.Printf("更新用户配置失败: %v\n", err)
		return
	}
	fmt.Printf("更新用户配置成功! (Code: %d, Msg: %s)\n", resp.Code, resp.Msg)
	fmt.Println()

	fmt.Println(">>> 开始测试获取用户配置...")
	config, _, err := client.GetUserConfig()
	if err != nil {
		fmt.Printf("获取用户配置失败: %v\n", err)
		return
	}
	fmt.Printf("获取用户配置成功! Config: %s\n", config.Config)
	fmt.Println()
}

// testUpdateKaConfig 更新卡密配置
func testUpdateKaConfig() {
	testKaLogin() //模拟先登录

	fmt.Println(">>> 开始测试更新卡密配置...")
	updateReq := kauth.UpdateCustomConfigReq{
		Config: "value123", //修改卡密配置
	}

	resp, err := client.UpdateKaConfig(updateReq)
	if err != nil {
		fmt.Printf("更新卡密配置失败: %v\n", err)
		return
	}
	fmt.Printf("更新卡密配置成功! (Code: %d, Msg: %s)\n", resp.Code, resp.Msg)
	fmt.Println()

	fmt.Println(">>> 开始测试获取卡密配置...")
	config, _, err := client.GetKaConfig()
	if err != nil {
		fmt.Printf("获取卡密配置失败: %v\n", err)
		return
	}
	fmt.Printf("获取卡密配置成功! Config: %s\n", config.Config)
	fmt.Println()
}

// ==================== 程序管理模块 ====================

// testGetProgramDetail 获取程序详情
func testGetProgramDetail() {
	fmt.Println(">>> 开始测试获取程序详情...")
	detail, _, err := client.GetProgramDetail()
	if err != nil {
		fmt.Printf("获取程序详情失败: %v\n", err)
		return
	}
	fmt.Printf("程序详情: ID=%d, 名称=%s, 状态=%s\n", detail.ProgramId, detail.Name, detail.Status)
	fmt.Println()
}

// testGetServerTime 获取服务器时间
func testGetServerTime() {
	fmt.Println(">>> 开始测试获取服务器时间...")
	timeResp, _, err := client.GetServerTime()
	if err != nil {
		fmt.Printf("获取服务器时间失败: %v\n", err)
		return
	}
	fmt.Printf("服务器时间: %s (TimeStamp: %d)\n", timeResp.ServerTimeStr, timeResp.ServerTimeMill)
	fmt.Println()
}

// ==================== 远程控制模块 ====================

// testGetRemoteVar 获取远程变量
func testGetRemoteVar() {
	fmt.Println(">>> 开始测试获取远程变量...")
	varReq := kauth.GetRemoteVarReq{
		Key: "server_status",
	}

	varResp, _, err := client.GetRemoteVar(varReq)
	if err != nil {
		fmt.Printf("获取远程变量失败: %v\n", err)
		return
	}
	fmt.Printf("远程变量值: %s\n", varResp.Value)
	fmt.Println()
}

// testGetRemoteData 获取远程数据
func testGetRemoteData() {
	fmt.Println(">>> 开始测试获取远程数据...")
	dataReq := kauth.GetRemoteVarReq{
		Key: "user_data",
	}

	dataResp, _, err := client.GetRemoteData(dataReq)
	if err != nil {
		fmt.Printf("获取远程数据失败: %v\n", err)
		return
	}
	fmt.Printf("远程数据值: %s\n", dataResp.Value)
	fmt.Println()
}

// testAddRemoteData 添加远程数据
func testAddRemoteData() {
	fmt.Println(">>> 开始测试添加远程数据...")
	addReq := kauth.RemoteDataAddReq{
		Key:   "new_key",
		Value: "new_value",
	}

	resp, err := client.AddRemoteData(addReq)
	if err != nil {
		fmt.Printf("添加远程数据失败: %v\n", err)
		return
	}
	fmt.Printf("添加远程数据成功! (Code: %d, Msg: %s)\n", resp.Code, resp.Msg)
	fmt.Println()
}

// testUpdateRemoteData 更新远程数据
func testUpdateRemoteData() {
	fmt.Println(">>> 开始测试更新远程数据...")
	updateReq := kauth.RemoteDataUpdateReq{
		Key:   "new_key",
		Value: "updated_value",
	}

	resp, err := client.UpdateRemoteData(updateReq)
	if err != nil {
		fmt.Printf("更新远程数据失败: %v\n", err)
		return
	}
	fmt.Printf("更新远程数据成功! (Code: %d, Msg: %s)\n", resp.Code, resp.Msg)
	fmt.Println()
}

// testDeleteRemoteData 删除远程数据
func testDeleteRemoteData() {
	fmt.Println(">>> 开始测试删除远程数据...")
	deleteReq := kauth.RemoteDataDeleteReq{
		Key: "new_key",
	}

	resp, err := client.DeleteRemoteData(deleteReq)
	if err != nil {
		fmt.Printf("删除远程数据失败: %v\n", err)
		return
	}
	fmt.Printf("删除远程数据成功! (Code: %d, Msg: %s)\n", resp.Code, resp.Msg)
	fmt.Println()
}

// testCallFunction 调用远程函数
func testCallFunction() {
	fmt.Println(">>> 开始测试调用远程函数...")
	funcReq := kauth.CallFunctionReq{
		FunctionName: "lua-demo",
		FunctionParams: []kauth.CallFunctionParamsReq{
			{ParamName: "param1", ParamValue: "2"},
			{ParamName: "param2", ParamValue: "5"},
		},
	}

	funcResp, _, err := client.CallFunction(funcReq)
	if err != nil {
		fmt.Printf("调用函数失败: %v\n", err)
		return
	}
	fmt.Printf("调用函数响应: %s\n", funcResp.Result)
	fmt.Println()
}

// testGetNewestScript 获取最新脚本
func testGetNewestScript() {
	fmt.Println(">>> 开始测试获取最新脚本...")
	scriptReq := kauth.GetNewestScriptReq{
		ScriptName: "main-script",
	}

	scriptResp, _, err := client.GetNewestScript(scriptReq)
	if err != nil {
		fmt.Printf("获取最新脚本失败: %v\n", err)
		return
	}
	fmt.Printf("脚本信息: 名称=%s, 版本=%s, 类型=%s, 発布时间=%s\n",
		scriptResp.ScriptName, scriptResp.VersionNumber, scriptResp.ScriptType, scriptResp.ScriptReleaseTime)
	fmt.Println()
}

// testScriptDownloadV2 脚本下载V2
func testScriptDownloadV2() {
	fmt.Println(">>> 开始测试脚本下载V2...")
	downloadReq := kauth.ScriptDownloadReq{
		ScriptName:    "main-script",
		VersionNumber: "1.0.0",
	}

	downloadResp, _, err := client.ScriptDownloadV2(downloadReq)
	if err != nil {
		fmt.Printf("脚本下载失败: %v\n", err)
		return
	}
	fmt.Printf("脚本下载成功! 下载地址=%s\n", downloadResp.DownloadUrl)
	fmt.Println()
}

// testGetMqttServerDetail 获取MQTT服务详情
func testGetMqttServerDetail() {
	fmt.Println(">>> 开始测试获取MQTT服务详情...")
	req := kauth.MqttServerDetailRequest{
		Id: "1999827468062515202",
	}

	data, _, err := client.GetMqttServerDetail(req)
	if err != nil {
		fmt.Printf("获取MQTT服务详情失败: %v\n", err)
		return
	}
	fmt.Printf("MQTT服务详情: 名称=%s, Host=%s, Port=%d\n", data.ServiceName, data.BrokerHost, data.BrokerPort)
	fmt.Println()
}

// ==================== 脚本错误模块 ====================

// testReportScriptError 报告脚本错误
func testReportScriptError() {
	fmt.Println(">>> 开始测试报告脚本错误...")
	errorReq := kauth.ConsumerProgramScriptErrorReportReq{
		ScriptName:   "main-script",
		ErrorMessage: "Variable not defined",
		StackTrace:   "line 10: undefined variable",
		Line:         10,
		OS:           "Windows",
		OSVersion:    "10.0.19041",
		DeviceId:     "device_12345",
	}

	resp, err := client.ReportScriptError(errorReq)
	if err != nil {
		fmt.Printf("报告脚本错误失败: %v\n", err)
		return
	}
	fmt.Printf("报告脚本错误成功! (Code: %d, Msg: %s)\n", resp.Code, resp.Msg)
	fmt.Println()
}

// ==================== 设备管理模块 ====================

// testCardUnBindDevice 卡密解绑设备(设备管理)
func testCardUnBindDevice() {
	fmt.Println(">>> 开始测试卡密解绑设备(设备管理)...")
	resp, err := client.CardUnBindDevice()
	if err != nil {
		fmt.Printf("卡密解绑设备失败: %v\n", err)
		return
	}
	fmt.Printf("卡密解绑设备成功! (Code: %d, Msg: %s)\n", resp.Code, resp.Msg)
	fmt.Println()
}
