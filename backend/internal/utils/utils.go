package utils

import (
	"crypto/rand"
	"encoding/base64"
)

func GenerateProjectKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "pk_" + base64.RawURLEncoding.EncodeToString(b), nil
}
