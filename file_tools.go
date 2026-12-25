package main

import (
	"crypto/rand"
	"encoding/base64"
)

func GenerateRandomFileName() string {
	randBytes := make([]byte, 32)
	rand.Read(randBytes)
	randomFileName := base64.RawURLEncoding.EncodeToString(randBytes)
	return randomFileName
}
