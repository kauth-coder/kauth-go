package main

import (
	"fmt"
	"kauth-go/kauth"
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
	// 测试卡密登录
	testKaLogin()

	// 测试获取用户信息
	testGetUserInfo()

	// 测试远程函数
	testCallFunction()

	// 测试解绑设备
	testUnbindDevice()

	// 测试心跳
	testPong()

	// 测试获取MQTT服务详情
	testGetMqttServerDetail()
}

// testKaLogin 测试卡密登录
func testKaLogin() {
	fmt.Println(">>> 开始测试卡密登录...")
	loginReq := kauth.LoginRequest{
		KaPwd:        "t0esv8d3",     // 卡密
		DeviceId:     "device_12345", // 设备ID
		PlatformType: "golang",       // 平台类型
	}

	loginResp, resp, err := client.KaLogin(loginReq)
	if err != nil {
		fmt.Printf("登录失败: %v (Code: %d, Msg: %s)\n", err, resp.Code, resp.Msg)
		return
	}
	// 这里可以直接访问 Token 等字段，无需类型断言
	fmt.Printf("登录成功! 用户: %s(%s), Token: %s\n", loginResp.NickName, loginResp.UserId, loginResp.Token)
	fmt.Println()
}

// testGetMqttServerDetail 测试获取MQTT服务详情
func testGetMqttServerDetail() {
	fmt.Println(">>> 开始测试获取MQTT服务详情...")
	req := kauth.MqttServerDetailRequest{
		Id: "1999827468062515202", // 假设服务ID为1
	}

	data, resp, err := client.GetMqttServerDetail(req)
	if err != nil {
		fmt.Printf("获取MQTT服务详情失败: %v\n", err)
		if resp != nil {
			fmt.Printf("原始响应: Code=%d, Msg=%s\n", resp.Code, resp.Msg)
		}
		return
	}
	fmt.Printf("获取MQTT服务详情成功! 服务名: %s, Host: %s, Port: %d\n", data.ServiceName, data.BrokerHost, data.BrokerPort)
	fmt.Println()
}

// testGetUserInfo 测试获取用户信息
func testGetUserInfo() {
	fmt.Println(">>> 开始测试获取用户信息...")
	userInfo, _, err := client.GetUserInfo()
	if err != nil {
		fmt.Printf("获取用户信息失败: %v\n", err)
		return
	}
	fmt.Printf("用户信息: 用户ID=%s, 到期时间=%s, 剩余点数=%d, 类型=%s 试用=%t \n",
		userInfo.UserId, userInfo.ServerExpireTime, userInfo.ServerRemainNum, userInfo.ServerType, userInfo.Trial)
	fmt.Println()
}

// testCallFunction 测试远程函数
func testCallFunction() {
	fmt.Println(">>> 开始测试远程函数...")
	funcReq := kauth.FunctionRequest{
		FunctionName: "lua-demo",
		FunctionParams: []kauth.FunctionParam{
			{ParamName: "param1", ParamValue: "2"},
			{ParamName: "param2", ParamValue: "5"},
		},
	}

	funcResp, _, err := client.CallFunction(funcReq)
	if err != nil {
		fmt.Printf("调用函数失败: %v\n", err)
		return
	}
	fmt.Printf("调用函数响应: %+v\n", funcResp)
	fmt.Println()
}

// testUnbindDevice 测试解绑设备
func testUnbindDevice() {
	fmt.Println(">>> 开始测试解绑设备...")
	unbindReq := kauth.UnbindDeviceRequest{
		LoginName:   "kauth_test",
		Password:    "kauth_test",
		CaptchaCode: "1234",
		CaptchaUuid: "a1b2c3d4e5f6g7h8i9j0",
		DeviceId:    "device_12345",
	}

	resp, err := client.UnbindDevice(unbindReq)
	if err != nil {
		fmt.Printf("解绑设备失败: %v\n", err)
		if resp != nil {
			fmt.Printf("原始响应: Code=%d, Msg=%s\n", resp.Code, resp.Msg)
		}
		return
	}
	fmt.Println("解绑设备成功!")
	fmt.Println()
}

// testPong 测试心跳
func testPong() {
	fmt.Println(">>> 开始测试心跳...")
	resp, err := client.Pong()
	if err != nil {
		fmt.Printf("心跳失败: %v\n", err)
		return
	}
	fmt.Printf("心跳成功! (Msg: %s)\n", resp.Msg)
	fmt.Println()
}
