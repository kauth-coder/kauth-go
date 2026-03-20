package kauth

// Config API配置
type Config struct {
	ApiDomain         string // 接口域名，如 https://api.kauth.cn
	ProgramId         int64  // 程序ID
	ProgramSecret     string // 程序密钥 (AES密钥)
	MerchantPublicKey string // 商户公钥 (RSA公钥)
}
