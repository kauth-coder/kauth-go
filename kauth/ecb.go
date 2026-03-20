package kauth

import "crypto/cipher"

// ecbEncrypter ECB 加密模式
type ecbEncrypter struct {
	b         cipher.Block
	blockSize int
}

func (e *ecbEncrypter) BlockSize() int { return e.blockSize }

func (e *ecbEncrypter) CryptBlocks(dst, src []byte) {
	if len(src)%e.blockSize != 0 {
		panic("crypto/cipher: input not full blocks")
	}
	if len(dst) < len(src) {
		panic("crypto/cipher: output smaller than input")
	}
	for len(src) > 0 {
		e.b.Encrypt(dst, src[:e.blockSize])
		dst = dst[e.blockSize:]
		src = src[e.blockSize:]
	}
}

// NewECBEncrypter 创建 ECB 加密器
func NewECBEncrypter(block cipher.Block) cipher.BlockMode {
	return &ecbEncrypter{b: block, blockSize: block.BlockSize()}
}

// ecbDecrypter ECB 解密模式
type ecbDecrypter struct {
	b         cipher.Block
	blockSize int
}

func (e *ecbDecrypter) BlockSize() int { return e.blockSize }

func (e *ecbDecrypter) CryptBlocks(dst, src []byte) {
	if len(src)%e.blockSize != 0 {
		panic("crypto/cipher: input not full blocks")
	}
	if len(dst) < len(src) {
		panic("crypto/cipher: output smaller than input")
	}
	for len(src) > 0 {
		e.b.Decrypt(dst, src[:e.blockSize])
		dst = dst[e.blockSize:]
		src = src[e.blockSize:]
	}
}

// NewECBDecrypter 创建 ECB 解密器
func NewECBDecrypter(block cipher.Block) cipher.BlockMode {
	return &ecbDecrypter{b: block, blockSize: block.BlockSize()}
}
