package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

// GenerateOpaqueToken 使用加密级随机数生成器生成指定字节长度的高熵不透明令牌（Base64URL 无填充）。
func GenerateOpaqueToken(numBytes int) (string, error) {
	if numBytes <= 0 {
		return "", fmt.Errorf("numBytes must be greater than 0, got %d", numBytes)
	}

	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate random bytes: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// EncryptAESGCM 使用 SHA-256 派生的 32 字节密钥对明文执行 AES-256-GCM 加密，返回 Base64URL（无填充）编码的 nonce||ciphertext。
func EncryptAESGCM(secret, plaintext string) (string, error) {
	if secret == "" {
		return "", errors.New("encryption secret must not be empty")
	}

	gcm, err := newAESGCM(secret)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate gcm nonce: %w", err)
	}

	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.RawURLEncoding.EncodeToString(sealed), nil
}

// DecryptAESGCM 使用同一密钥校验并解密 EncryptAESGCM 输出的密文。
func DecryptAESGCM(secret, ciphertext string) (string, error) {
	if secret == "" {
		return "", errors.New("decryption secret must not be empty")
	}
	if ciphertext == "" {
		return "", errors.New("ciphertext must not be empty")
	}

	raw, err := base64.RawURLEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", fmt.Errorf("decode ciphertext: %w", err)
	}

	gcm, err := newAESGCM(secret)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(raw) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	nonce, payload := raw[:nonceSize], raw[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, payload, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt ciphertext: %w", err)
	}
	return string(plaintext), nil
}

func newAESGCM(secret string) (cipher.AEAD, error) {
	derivedKey := sha256.Sum256([]byte(secret))
	block, err := aes.NewCipher(derivedKey[:])
	if err != nil {
		return nil, fmt.Errorf("create aes cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create gcm: %w", err)
	}
	return gcm, nil
}
