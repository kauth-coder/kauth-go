# kauth-go

Go 语言版本的卡密网络验证客户端 SDK，支持卡密登录、账号登录、试用登录、远程控制、脚本管理等功能。

**支持平台：懒人精灵、AutoGo 等 Go 语言运行环境**

官网: https://kauth.cn

## 快速开始

### 1. 安装

```bash
go get github.com/kauth-coder/kauth-go
```

### 2. 复制运行

将以下代码保存为 `main.go`，修改配置后直接运行即可测试：

```go
package main

import (
    "fmt"
    "github.com/kauth-coder/kauth-go/kauth"
)

var client *kauth.KauthApi

func init() {
    config := kauth.Config{
        ApiDomain:         "https://api.kauth.cn",
        ProgramId:         1234567890123456789,          // 程序 ID
        ProgramSecret:     "your_program_secret",        // 程序密钥
        MerchantPublicKey: "your_merchant_public_key",   // 商户公钥
    }
    client = kauth.NewKauthApi(config, kauth.SignTypeRSA)

    // 设备 ID 根据实际运行环境获取（PC端、懒人精灵等）
    loginReq := kauth.LoginRequest{
        KaPwd:    "your_card_password",   // 替换为你的卡密
        DeviceId: "your_device_id",       // 替换为你的设备ID
    }

    loginResp, resp, err := client.KaLogin(loginReq)
    if err != nil {
        fmt.Printf("登录失败: %v\n", err)
        return
    }
    fmt.Printf("登录成功! 用户: %s(%s)\n", loginResp.NickName, loginResp.UserID)
}
```

运行：
```bash
go run main.go
```

## 功能模块

### 用户认证模块

#### 1. 获取图形验证码

```go
func testGetCaptcha() {
    captchaReq := kauth.CaptchaRequest{
        UUID: kauth.GenerateUUID(),  // 生成唯一标识
    }
    
    resp, _, err := client.GetCaptcha(captchaReq)
    if err != nil {
        fmt.Printf("获取验证码失败: %v\n", err)
        return
    }
    fmt.Printf("UUID: %s\n验证码(base64): %s\n", resp.UUID, resp.CaptchaBase64)
}
```

#### 2. 试用登录

```go
func testTrialLogin() {
    trialReq := kauth.TrialLoginReq{
        DeviceId: "your_device_id",  // 设备 ID
    }
    
    loginResp, resp, err := client.TrialLogin(trialReq)
    if err != nil {
        fmt.Printf("试用登录失败: %v (Code: %d, Msg: %s)\n", err, resp.Code, resp.Msg)
        return
    }
    fmt.Printf("试用登录成功! 用户: %s(%s)\n", loginResp.NickName, loginResp.UserID)
}
```

#### 3. 卡密登录

```go
func testKaLogin() {
    loginReq := kauth.LoginRequest{
        KaPwd:    "your_card_password",   // 卡密
        DeviceId: "your_device_id",        // 设备 ID
    }
    
    loginResp, resp, err := client.KaLogin(loginReq)
    if err != nil {
        fmt.Printf("登录失败: %v (Code: %d, Msg: %s)\n", err, resp.Code, resp.Msg)
        return
    }
    fmt.Printf("登录成功! 用户: %s(%s), Token: %s\n", loginResp.NickName, loginResp.UserID, loginResp.Token)
}
```

#### 4. 账号密码登录

```go
func testPwdLogin() {
    loginReq := kauth.PwdLoginRequest{
        LoginName:   "your_username",      // 登录账号
        Password:    "your_password",      // 登录密码
        CaptchaCode: "",                    // 验证码(可选)
        CaptchaUuid: "",                    // 验证码UUID(可选)
        DeviceId:    "your_device_id",     // 设备 ID
    }
    
    loginResp, resp, err := client.PwdLogin(loginReq)
    if err != nil {
        fmt.Printf("登录失败: %v\n", err)
        return
    }
    fmt.Printf("登录成功! 用户: %s(%s)\n", loginResp.NickName, loginResp.UserID)
}
```

#### 5. 获取用户信息

```go
func testGetUserInfo() {
    userInfo, _, err := client.GetUserInfo()
    if err != nil {
        fmt.Printf("获取用户信息失败: %v\n", err)
        return
    }
    fmt.Printf("用户信息: ID=%s, 到期时间=%s, 剩余点数=%d, 类型=%s, 试用=%t\n",
        userInfo.UserId, userInfo.ServerExpireTime, userInfo.ServerRemainNum, userInfo.ServerType, userInfo.Trial)
}
```

#### 6. 退出登录

```go
func testLoginOut() {
    resp, err := client.LoginOut()
    if err != nil {
        fmt.Printf("退出登录失败: %v\n", err)
        return
    }
    fmt.Printf("退出登录成功! (Code: %d, Msg: %s)\n", resp.Code, resp.Msg)
}
```

### 程序管理模块

#### 获取程序详情

```go
func testGetProgramDetail() {
    detail, _, err := client.GetProgramDetail()
    if err != nil {
        fmt.Printf("获取程序详情失败: %v\n", err)
        return
    }
    fmt.Printf("程序详情: ID=%s, 名称=%s, 状态=%s\n", detail.ProgramId, detail.Name, detail.Status)
}
```

#### 获取服务器时间

```go
func testGetServerTime() {
    timeResp, _, err := client.GetServerTime()
    if err != nil {
        fmt.Printf("获取服务器时间失败: %v\n", err)
        return
    }
    fmt.Printf("服务器时间: %s\n", timeResp.ServerTimeStr)
}
```

### 远程控制模块

#### 获取远程变量

```go
func testGetRemoteVar() {
    varReq := kauth.GetRemoteVarReq{
        Key: "server_status",  // 变量名
    }
    
    varResp, _, err := client.GetRemoteVar(varReq)
    if err != nil {
        fmt.Printf("获取远程变量失败: %v\n", err)
        return
    }
    fmt.Printf("远程变量值: %s\n", varResp.Value)
}
```

#### 调用远程函数

支持 JavaScript 和 Lua 脚本。

**JavaScript 示例：**
```javascript
function calculate(a, b) {
    return a + b;
}
calculate(param1, param2);
```

**Lua 示例：**
```lua
--lua
local result = param1 * param2
return result
```

**调用代码：**
```go
func testCallFunction() {
    funcReq := kauth.CallFunctionReq{
        FunctionName: "your_function_name",  // 函数名称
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
    fmt.Printf("函数执行结果: %s\n", funcResp.Result)
}
```

#### 获取最新脚本

可用于获取远程的 Lua 脚本、文本文件、二进制文件等。

```go
func testGetNewestScript() {
    scriptReq := kauth.GetNewestScriptReq{
        ScriptName: "my_script",  // 脚本名称
    }
    
    scriptResp, _, err := client.GetNewestScript(scriptReq)
    if err != nil {
        fmt.Printf("获取脚本信息失败: %v\n", err)
        return
    }
    
    // 获取下载地址
    downloadReq := kauth.ScriptDownloadReq{
        ScriptName:    scriptResp.ScriptName,
        VersionNumber: scriptResp.VersionNumber,
    }
    
    downloadResp, _, err := client.ScriptDownloadV2(downloadReq)
    if err != nil {
        fmt.Printf("获取下载地址失败: %v\n", err)
        return
    }
    fmt.Printf("下载地址: %s\n", downloadResp.DownloadUrl)
}
```

### 设备管理模块

#### 卡密解绑设备

```go
func testCardUnBindDevice() {
    resp, err := client.CardUnBindDevice()
    if err != nil {
        fmt.Printf("解绑设备失败: %v\n", err)
        return
    }
    fmt.Printf("解绑设备成功! (Code: %d, Msg: %s)\n", resp.Code, resp.Msg)
}
```

### 配置管理模块

#### 更新/获取用户配置

```go
func testUpdateUserConfig() {
    // 先登录
    testKaLogin()
    
    // 更新配置
    updateReq := kauth.UpdateCustomConfigReq{
        Config: "dark",  // 配置内容
    }
    resp, err := client.UpdateUserConfig(updateReq)
    if err != nil {
        fmt.Printf("更新配置失败: %v\n", err)
        return
    }
    
    // 获取配置
    config, _, err := client.GetUserConfig()
    if err != nil {
        fmt.Printf("获取配置失败: %v\n", err)
        return
    }
    fmt.Printf("用户配置: %s\n", config.Config)
}
```

## 错误处理

Go 语言使用多返回值进行错误处理，所有 API 调用都会返回 `(response, rawResponse, error)` 三个值。

```go
response, rawResponse, err := client.SomeApi(request)
if err != nil {
    // 网络错误或解析错误
    fmt.Printf("请求失败: %v\n", err)
    return
}

if rawResponse.Code != 200 {
    // API 返回错误码
    fmt.Printf("API 错误: Code=%d, Msg=%s\n", rawResponse.Code, rawResponse.Msg)
    return
}

// 使用 response
```

## 签名类型

SDK 支持两种签名方式：

```go
// RSA 签名（默认，推荐）
client = kauth.NewKauthApi(config, kauth.SignTypeRSA)

// MD5 签名
client = kauth.NewKauthApi(config, kauth.SignTypeMD5)
```

## 完整示例（卡密登录）

```go
package main

import (
    "fmt"
    "github.com/kauth-coder/kauth-go/kauth"
)

var client *kauth.KauthApi

func init() {
    config := kauth.Config{
        ApiDomain:         "https://api.kauth.cn",
        ProgramId:         1234567890123456789,
        ProgramSecret:     "your_program_secret",
        MerchantPublicKey: "your_merchant_public_key",
    }
    client = kauth.NewKauthApi(config, kauth.SignTypeRSA)
}

func main() {
    // 获取设备 ID（根据实际运行环境获取）
    deviceId := getDeviceId()
    
    // 卡密登录
    loginReq := kauth.LoginRequest{
        KaPwd:    "your_card_password",   // 替换为你的卡密
        DeviceId: deviceId,
    }
    
    loginResp, resp, err := client.KaLogin(loginReq)
    if err != nil {
        fmt.Printf("登录失败: %v\n", err)
        return
    }
    
    if resp.Code == 200 {
        fmt.Printf("登录成功! 用户: %s\n", loginResp.NickName)
        
        // 获取用户信息
        userInfo, _, _ := client.GetUserInfo()
        fmt.Printf("到期时间: %s\n", userInfo.ServerExpireTime)
    } else {
        fmt.Printf("登录失败: %s\n", resp.Msg)
    }
}
```

## 运行测试

```bash
cd kauth-go
go run main.go
```

注释/取消注释 `main()` 函数中的测试函数来测试不同功能。
