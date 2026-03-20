package kauth

import (
	"crypto/aes"
	"encoding/base64"
)

// Encrypt 加密
// key: 密钥字符串 (16/24/32字节)
// plaintext: 待加密的字符串
// 返回: Base64编码的密文
func Encrypt(key, plaintext string) (string, error) {
	keyBytes := []byte(key)
	encrypted, err := aesECBEncrypt([]byte(plaintext), keyBytes)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(encrypted), nil
}

// Decrypt 解密
// key: 密钥字符串 (16/24/32字节)
// ciphertext: Base64编码的密文
// 返回: 解密后的字符串
func Decrypt(key, ciphertext string) (string, error) {
	keyBytes := []byte(key)
	decoded, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}
	decrypted, err := aesECBDecrypt(decoded, keyBytes)
	if err != nil {
		return "", err
	}
	return string(decrypted), nil
}

// ZeroPadding 实现 ZeroPadding 填充
func ZeroPadding(src []byte, blockSize int) []byte {
	paddingLen := blockSize - (len(src) % blockSize)
	padding := make([]byte, paddingLen)
	for i := range padding {
		padding[i] = 0x00
	}
	return append(src, padding...)
}

// ZeroUnpadding 移除 ZeroPadding 填充
func ZeroUnpadding(src []byte) []byte {
	trimmed := 0
	for i := len(src) - 1; i >= 0; i-- {
		if src[i] != 0x00 {
			trimmed = i + 1
			break
		}
	}
	return src[:trimmed]
}

// aesECBEncrypt 内部 AES ECB 加密实现
func aesECBEncrypt(src, key []byte) ([]byte, error) {
	keyLen := len(key)
	if keyLen != 16 && keyLen != 24 && keyLen != 32 {
		return nil, ErrInvalidKeyLength
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	src = ZeroPadding(src, block.BlockSize())
	mode := NewECBEncrypter(block)

	dst := make([]byte, len(src))
	mode.CryptBlocks(dst, src)

	return dst, nil
}

// aesECBDecrypt 内部 AES ECB 解密实现
func aesECBDecrypt(src, key []byte) ([]byte, error) {
	keyLen := len(key)
	if keyLen != 16 && keyLen != 24 && keyLen != 32 {
		return nil, ErrInvalidKeyLength
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	mode := NewECBDecrypter(block)

	dst := make([]byte, len(src))
	mode.CryptBlocks(dst, src)

	dst = ZeroUnpadding(dst)

	return dst, nil
}
