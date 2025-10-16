package utils

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

const Base62Chars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func Base62Encode(num uint64) string {
	if num == 0 {
		return string(Base62Chars[0])
	}

	encoded := make([]byte, 0)
	for num > 0 {
		remainder := num % 62
		num = num / 62
		encoded = append([]byte{Base62Chars[remainder]}, encoded...)
	}
	return string(encoded)
}
func GenerateShortCode(originalURL, secret string, length int) string {
	if length <= 0 || length > 10 {
		length = 8 // default length
	}

	// Create HMAC using SHA256
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(originalURL))
	hashBytes := h.Sum(nil)

	// Convert first 8 bytes of hash to uint64 (for base62)
	hashPrefix := binary.BigEndian.Uint64(hashBytes[:8])
	code := Base62Encode(hashPrefix)

	// Truncate to desired length
	if len(code) > length {
		code = code[:length]
	}
	return code
}
func GenerateShortCodeWithRetry(originalURL, secret string, length int) string {
	attempt := 5
	data := originalURL
	if attempt > 0 {
		data = fmt.Sprintf("%s:%d", originalURL, attempt)
	}
	for attempt--; attempt > 0; attempt-- {
		code := GenerateShortCode(data, secret, length)
		if code != "" {
			return code
		}
		data = fmt.Sprintf("%s:%d", originalURL, attempt)
	}
	return ""
}
