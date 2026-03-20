package kauth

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
	if data.Token != "" {
		api.SetToken(data.Token)
	}

	return data, resp, nil
}

// GetUserInfo 获取用户信息
func (api *KauthApi) GetUserInfo() (*UserInfoResponse, *Response, error) {
	// 接口无需参数，传 nil 即可，底层会自动处理
	return Request[UserInfoResponse](api, "/api/consumer/user/userInfo", nil)
}

// CallFunction 调用远程函数
func (api *KauthApi) CallFunction(req FunctionRequest) (*FunctionResponse, *Response, error) {
	return Request[FunctionResponse](api, "/api/consumer/remote/callFunction", req)
}

// UnbindDevice 解绑设备(账户体系)
func (api *KauthApi) UnbindDevice(req UnbindDeviceRequest) (*Response, error) {
	_, resp, err := Request[EmptyResponse](api, "/api/consumer/user/unbindDevice", req)
	return resp, err
}

// Pong 心跳保活
func (api *KauthApi) Pong() (*Response, error) {
	_, resp, err := Request[EmptyResponse](api, "/api/consumer/user/pong", nil)
	return resp, err
}

// GetMqttServerDetail 获取MQTT服务详情
func (api *KauthApi) GetMqttServerDetail(req MqttServerDetailRequest) (*MqttServerDetailResponse, *Response, error) {
	return Request[MqttServerDetailResponse](api, "/api/consumer/cloud/monitor/serverDetail", req)
}
