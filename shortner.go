package main

import (
	"math/rand"
	"time"
)

type shortner interface {
	GenerateAndStoreShortCode(string) string
	storeShortCode(string, string) error
	FetchShortCode(string) string
	FetchUrl(string) string
}

func GenerateShortCode() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	const codeLength = 6
	
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	
	shortCode := make([]byte, codeLength)
	for i := range shortCode {
		shortCode[i] = charset[r.Intn(len(charset))]
	}
	return string(shortCode)
}
