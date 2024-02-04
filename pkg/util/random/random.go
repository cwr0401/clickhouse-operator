package random

import (
	"math/rand"
	"time"
)

func RandomString(n int) string {
	const letters = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	bytes := make([]byte, n)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	for i := 0; i < n; i++ {
		bytes[i] = letters[r.Intn(len(letters))]
	}
	return string(bytes)
}
