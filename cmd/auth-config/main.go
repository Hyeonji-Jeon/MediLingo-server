package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	var passwordBytes [24]byte
	var key [32]byte
	rand.Read(passwordBytes[:])
	rand.Read(key[:])
	password := base64.RawURLEncoding.EncodeToString(passwordBytes[:])
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Shared password (password manager only): %s\n", password)
	fmt.Printf("AUTH_PASSWORD_HASH=%s\n", hash)
	fmt.Printf("AUTH_SESSION_KEY=%s\n", base64.RawURLEncoding.EncodeToString(key[:]))
}
