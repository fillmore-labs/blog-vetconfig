package main

import (
	"crypto/aes"
	"errors"
	"fmt"
)

func main() {
	key := []byte("My kung fu is better than yours")
	_, err := aes.NewCipher(key)

	if _, ok := errors.AsType[*aes.KeySizeError](err); ok {
		fmt.Printf("AES keys must be 16, 24 or 32 bytes long, got %d bytes.\n", len(key))
	} else if err != nil {
		fmt.Println(err)
	}
}
