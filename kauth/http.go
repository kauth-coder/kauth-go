package kauth

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// SignType 签名类型
type SignType int

const (
	SignTypeRSA SignType = iota + 1
	SignTypeECC
	SignTypeHMACSHA256
)

// KauthApi API客户端
type KauthApi struct {
	config          Config
	defaultSignType SignType
	client          *http.Client
	accessToken     string
	mu              sync.RWMutex
}

// NewKauthApi 创建API客户端
func NewKauthApi(config Config, signType SignType) *KauthApi {
	config.MerchantPublicKey = "-----BEGIN PUBLIC KEY-----\n" + config.MerchantPublicKey + "\n-----END PUBLIC KEY-----"
	return &KauthApi{
		config:          config,
		defaultSignType: signType,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// SetToken 设置访问令牌
func (api *KauthApi) SetToken(token string) {
	api.mu.Lock()
	defer api.mu.Unlock()
	api.accessToken = token
}

// GetToken 获取访问令牌
func (api *KauthApi) GetToken() string {
	api.mu.RLock()
	defer api.mu.RUnlock()
	return api.accessToken
}

// Post 发起 POST 请求
// path: 接口路径，如 /api/user/login
// body: 请求体（任意类型，会自动转为 JSON）
// 返回: 解密后的响应数据
func (api *KauthApi) Post(path string, body interface{}) (*Response, error) {
	resp, decryptedBytes, err := api.doRequest(path, body)
	if err != nil {
		return nil, err
	}

	// 兼容旧逻辑：将解密后的 bytes 解析为 interface{} 放入 Data
	if len(decryptedBytes) > 0 {
		var data interface{}
		if err := json.Unmarshal(decryptedBytes, &data); err != nil {
			return nil, fmt.Errorf("解密数据解析失败: %v", err)
		}
		resp.Data = data
	}

	return resp, nil
}

// Request 发起泛型请求
// T: 期望的响应数据类型
// 返回: 响应数据, 原始响应对象, 错误
func Request[T any](api *KauthApi, path string, body interface{}) (*T, *Response, error) {
	resp, decryptedBytes, err := api.doRequest(path, body)
	if err != nil {
		return nil, nil, err
	}

	if resp.Code != 200 {
		return nil, resp, &ApiError{Code: resp.Code, Msg: resp.Msg}
	}

	if len(decryptedBytes) == 0 {
		// 如果没有数据返回，返回空值
		return new(T), resp, nil
	}

	var result T
	if err := json.Unmarshal(decryptedBytes, &result); err != nil {
		return nil, resp, fmt.Errorf("响应数据解析失败: %v", err)
	}

	return &result, resp, nil
}

// doRequest 执行请求的核心逻辑
// 返回: 基础响应结构, 解密后的Data字节, 错误
func (api *KauthApi) doRequest(path string, body interface{}) (*Response, []byte, error) {
	// 1. 序列化请求体
	var plainBody string
	if body != nil {
		bodyBytes, err := json.Marshal(body)
		if err != nil {
			return nil, nil, fmt.Errorf("请求体序列化失败: %v", err)
		}
		plainBody = string(bodyBytes)
	} else {
		plainBody = "{}"
	}

	// 2. AES 加密请求体
	encryptedBody, err := Encrypt(api.config.ProgramSecret, plainBody)
	if err != nil {
		return nil, nil, fmt.Errorf("请求体加密失败: %v", err)
	}

	// 3. 生成签名参数
	nonce := fmt.Sprintf("%d", time.Now().UnixNano())
	timestamp := time.Now().UnixMilli()

	// 4. 计算签名
	signTemplate := fmt.Sprintf("url:%s\nbody:%s\nnonce:%s\ntime:%d", path, plainBody, nonce, timestamp)
	md5Value := MD5(signTemplate)

	var sign string
	switch api.defaultSignType {
	case SignTypeRSA:
		sign, err = PublicEncrypt(api.config.MerchantPublicKey, md5Value)
		if err != nil {
			return nil, nil, fmt.Errorf("RSA签名失败: %v", err)
		}
	default:
		return nil, nil, fmt.Errorf("不支持的签名类型: %d", api.defaultSignType)
	}

	// 5. 构建请求
	url := api.config.ApiDomain + path
	req, err := http.NewRequest("POST", url, bytes.NewBufferString(encryptedBody))
	if err != nil {
		return nil, nil, fmt.Errorf("创建请求失败: %v", err)
	}

	// 6. 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Program-Id", fmt.Sprintf("%d", api.config.ProgramId))
	req.Header.Set("ka-nonce", nonce)
	req.Header.Set("ka-time", fmt.Sprintf("%d", timestamp))
	req.Header.Set("ka-sign-type", "RSA")
	req.Header.Set("ka-sign", sign)

	// 如果有 Token，自动携带
	token := api.GetToken()
	if token != "" {
		req.Header.Set("accesstoken", token)
	}

	// 7. 发送请求
	resp, err := api.client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("请求失败: %v", err)
	}
	defer resp.Body.Close()

	// 8. 读取响应
	respBytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, fmt.Errorf("读取响应失败: %v", err)
	}

	// 9. 解析响应
	var parseResult Response
	if err := json.Unmarshal(respBytes, &parseResult); err != nil {
		return nil, nil, fmt.Errorf("响应解析失败: %v", err)
	}

	// 10. 如果请求不成功，直接返回
	if parseResult.Code != 200 {
		return &parseResult, nil, nil
	}

	// 11. 获取响应头
	responseNonce := resp.Header.Get("ka-nonce")
	responseTime := resp.Header.Get("ka-time")
	responseSign := resp.Header.Get("ka-sign")

	if responseNonce == "" || responseTime == "" || responseSign == "" {
		return nil, nil, fmt.Errorf("响应头不完整")
	}

	// 12. 验证时间戳
	responseTimestamp, _ := strconv.ParseInt(responseTime, 10, 64)
	if time.Now().UnixMilli()-responseTimestamp > 120000 {
		return nil, nil, fmt.Errorf("响应超时")
	}

	// 13. AES 解密响应体
	var decryptedBody string
	if parseResult.Data != nil {
		// data 已经是加密字符串，直接使用
		encryptedData, ok := parseResult.Data.(string)
		if !ok {
			return nil, nil, fmt.Errorf("响应数据格式错误")
		}
		decryptedBody, err = Decrypt(api.config.ProgramSecret, encryptedData)
		if err != nil {
			return nil, nil, fmt.Errorf("响应体解密失败: %v", err)
		}
	}

	// 14. 验证服务器签名
	signTemplate = fmt.Sprintf("url:%s\nbody:%s\nnonce:%s\ntime:%s", path, decryptedBody, responseNonce, responseTime)
	verifyMd5Value := MD5(signTemplate)

	decryptedSign, err := PublicDecrypt(api.config.MerchantPublicKey, responseSign)
	if err != nil {
		return &Response{
			Code: 0,
			Msg:  fmt.Sprintf("服务器签名解密失败: %v", err),
		}, nil, nil
	}

	// 简化处理：取解密结果的末尾32位（MD5值长度）进行比较
	decryptedMd5 := decryptedSign
	if len(decryptedSign) > 32 {
		decryptedMd5 = decryptedSign[len(decryptedSign)-32:]
	}

	if decryptedMd5 != verifyMd5Value {
		return &Response{
			Code: 0,
			Msg:  "服务器签名校验失败",
		}, nil, nil
	}

	return &parseResult, []byte(decryptedBody), nil
}
