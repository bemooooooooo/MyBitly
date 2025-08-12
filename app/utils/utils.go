package utils

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
)

// The function `CreateShortCode` generates a random short code of a specified length using base64
// encoding.
func CreateShortCode(l int) (string, error) {
	if l <= 0 {
		return "", errors.New("длина должна быть положительной")
	}
	byteLength := (l * 6) / 8
	if (l*6)%8 != 0 {
		byteLength++
	}
	randomBytes := make([]byte, byteLength)
	_, errorRand := rand.Read(randomBytes)
	if errorRand != nil {
		return "", errors.New("ошибка в генерации кода")
	}
	short_code := base64.URLEncoding.EncodeToString(randomBytes)
	short_code = short_code[:l]
	return short_code, nil
}
