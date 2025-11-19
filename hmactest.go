package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"hash"
)

//http://www.jokecamp.com/blog/examples-of-creating-base64-hashes-using-hmac-sha256-in-different-languages
func ComputeHmac256(message string, secret string) string {
	key := []byte(secret)
	h := hmac.New(sha256.New, key)
	h.Write([]byte(message))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func computeHmac(alg, message, secret string) string {
	key := []byte(secret)

	var h hash.Hash

	if alg == "HS256" {
		h = hmac.New(sha256.New, key)
	}

	if alg == "HS384" {
		h = hmac.New(sha512.New384, key)
	}

	if alg == "HS512" {
		h = hmac.New(sha512.New, key)
	}

	h.Write([]byte(message))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}


func PasswordHash(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func PasswordVerify(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}


func main() {
	//fmt.Println(computeHmac("HS512", "Message", "secret"))
	//fmt.Println(computeHmac("HS384", "Message", "secret"))
	//fmt.Println(computeHmac("HS256", "***", "secret"))
	fmt.Println(PasswordHash("q12345"))
}