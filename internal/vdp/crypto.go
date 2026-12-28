package vdp

import (
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"encoding/base64"
	"fmt"
	"io"
	"strings"
)

// encryptPayload 复刻 App 的加密：json → gzip → base64 → AES-CBC(key=secretKey, iv=MD5(reqID)) → base64。
func encryptPayload(plain []byte, secretKey, reqID string) (string, error) {
	var compressed bytes.Buffer
	zw := gzip.NewWriter(&compressed)
	if _, err := zw.Write(plain); err != nil {
		return "", fmt.Errorf("gzip 压缩: %w", err)
	}
	if err := zw.Close(); err != nil {
		return "", fmt.Errorf("gzip 压缩: %w", err)
	}
	inner := base64.StdEncoding.EncodeToString(compressed.Bytes())

	sealed, err := aesCBCEncrypt([]byte(inner), []byte(secretKey), ivFor(reqID))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// decryptPayload 是 encryptPayload 的逆过程（properties/get/res 的 rs 字段）。
func decryptPayload(rs, secretKey, reqID string) ([]byte, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(rs))
	if err != nil {
		return nil, fmt.Errorf("rs 不是合法 base64: %w", err)
	}
	plain, err := aesCBCDecrypt(raw, []byte(secretKey), ivFor(reqID))
	if err != nil {
		return nil, err
	}
	inner := strings.TrimSpace(string(plain))
	compressed, err := base64.StdEncoding.DecodeString(inner)
	if err != nil {
		return nil, fmt.Errorf("解密结果不是合法 base64: %w", err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, fmt.Errorf("gunzip: %w", err)
	}
	defer zr.Close()
	out, err := io.ReadAll(zr)
	if err != nil {
		return nil, fmt.Errorf("gunzip: %w", err)
	}
	return out, nil
}

func ivFor(reqID string) []byte {
	sum := md5.Sum([]byte(reqID))
	return sum[:]
}

func aesCBCEncrypt(plain, key, iv []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("AES 密钥不可用（secretKey 长度 %d）: %w", len(key), err)
	}
	padded := pkcs7Pad(plain, block.BlockSize())
	out := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(out, padded)
	return out, nil
}

func aesCBCDecrypt(data, key, iv []byte) ([]byte, error) {
	if len(data) == 0 || len(data)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("密文长度不是 16 的倍数: %d", len(data))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("AES 密钥不可用（secretKey 长度 %d）: %w", len(key), err)
	}
	out := make([]byte, len(data))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(out, data)
	return pkcs7Unpad(out, block.BlockSize())
}

func pkcs7Pad(data []byte, blockSize int) []byte {
	pad := blockSize - len(data)%blockSize
	out := make([]byte, 0, len(data)+pad)
	out = append(out, data...)
	for i := 0; i < pad; i++ {
		out = append(out, byte(pad))
	}
	return out
}

func pkcs7Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, fmt.Errorf("明文长度不合法: %d", len(data))
	}
	pad := int(data[len(data)-1])
	if pad < 1 || pad > blockSize {
		return nil, fmt.Errorf("PKCS7 填充不合法（secretKey 或 iv 不对？）")
	}
	for _, b := range data[len(data)-pad:] {
		if int(b) != pad {
			return nil, fmt.Errorf("PKCS7 填充不合法（secretKey 或 iv 不对？）")
		}
	}
	return data[:len(data)-pad], nil
}
