package kauth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"math/big"
)

var ErrInvalidKey = errors.New("invalid key")

// PrivateEncrypt 私钥签名
// privateKey: PEM格式的私钥字符串
// plaintext: 待签名的字符串
// 返回: Base64编码的签名
func PrivateEncrypt(privateKey, plaintext string) (string, error) {
	block, _ := pem.Decode([]byte(privateKey))
	if block == nil {
		return "", ErrInvalidKey
	}

	priv, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return "", err
	}

	rsaKey := priv.(*rsa.PrivateKey)

	signature, err := rsa.SignPKCS1v15(rand.Reader, rsaKey, 0, []byte(plaintext))
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(signature), nil
}

// PublicDecrypt 公钥解密（用于验签场景）
// publicKey: PEM格式的公钥字符串
// ciphertext: Base64编码的密文（服务器用私钥加密的签名）
// 返回: 解密后的字符串
func PublicDecrypt(publicKey, ciphertext string) (string, error) {
	block, _ := pem.Decode([]byte(publicKey))
	if block == nil {
		return "", ErrInvalidKey
	}

	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return "", err
	}

	rsaKey := pub.(*rsa.PublicKey)

	decoded, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	// 使用公钥进行 RSA 解密（验签）
	// 数学原理：RSA 加密 c = m^e mod n，解密 m = c^d mod n
	// 服务器用私钥签名：sig = md5^d mod n
	// 客户端用公钥验签：md5 = sig^e mod n
	// decoded 是服务器返回的签名（已经过 RSA 私钥运算），直接用公钥做幂运算
	m := new(big.Int).SetBytes(decoded)
	plaintext := m.Exp(m, big.NewInt(int64(rsaKey.E)), rsaKey.N)

	// 结果是 PKCS1 v1.5 填充格式：00 02 [非零填充] 00 [原始数据]
	// 需要找到 00 分隔符后面的数据
	data := plaintext.Bytes()
	expectedLen := (rsaKey.N.BitLen() + 7) / 8

	// 如果长度不够，说明前面有 0 被丢掉了
	if len(data) < expectedLen {
		padding := make([]byte, expectedLen-len(data))
		data = append(padding, data...)
	}

	// 找到 00 分隔符（PKCS1 填充格式）
	start := 0
	for start < len(data) && data[start] != 0 {
		start++
	}
	start++ // 跳过 0x00
	return string(data[start:]), nil
}

// PublicEncrypt 公钥加密
// publicKey: PEM格式的公钥字符串
// plaintext: 待加密的字符串
// 返回: Base64编码的密文
func PublicEncrypt(publicKey, plaintext string) (string, error) {
	block, _ := pem.Decode([]byte(publicKey))
	if block == nil {
		return "", ErrInvalidKey
	}

	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return "", err
	}

	rsaKey := pub.(*rsa.PublicKey)

	ciphertext, err := rsa.EncryptPKCS1v15(rand.Reader, rsaKey, []byte(plaintext))
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// PrivateDecrypt 私钥解密
// privateKey: PEM格式的私钥字符串
// ciphertext: Base64编码的密文
// 返回: 解密后的字符串
func PrivateDecrypt(privateKey, ciphertext string) (string, error) {
	block, _ := pem.Decode([]byte(privateKey))
	if block == nil {
		return "", ErrInvalidKey
	}

	priv, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return "", err
	}

	rsaKey := priv.(*rsa.PrivateKey)

	decoded, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	plaintext, err := rsa.DecryptPKCS1v15(rand.Reader, rsaKey, decoded)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}
