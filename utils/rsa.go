package utils

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
)

func GenerateNewKeys() (publicKey *rsa.PublicKey, privateKey *rsa.PrivateKey, err error) {

	privateKey, err = rsa.GenerateKey(rand.Reader, 2048)

	if err == nil {
		return &privateKey.PublicKey, privateKey, err
	}

	return nil, privateKey, err
}

func PrepareNewKeys() (publicKeyValue, privateKeyValue string, err error) {

	publicKey, privateKey, errNewKeys := GenerateNewKeys()

	if errNewKeys != nil {
		err = errNewKeys
		return
	}

	publicKeyValue, err = EncryptText(MarshalPublicKey(publicKey))

	if err != nil {
		return
	}

	privateKeyValue, err = EncryptText(MarshalPrivateKey(privateKey))

	if err != nil {
		return
	}

	return
}

func MarshalPrivateKey(privateKey *rsa.PrivateKey) string {

	privateKeyData := x509.MarshalPKCS1PrivateKey(privateKey)

	return base64.StdEncoding.EncodeToString(privateKeyData)
}

func UnMarshalPrivateKey(privateKeyStr string) (*rsa.PrivateKey, error) {

	privateKeyData, err := base64.StdEncoding.DecodeString(privateKeyStr)

	if err != nil {
		return nil, err
	}

	privateKey, err1 := x509.ParsePKCS1PrivateKey(privateKeyData)

	return privateKey, err1
}

func MarshalPublicKey(publicKey *rsa.PublicKey) string {

	publicKeyData := x509.MarshalPKCS1PublicKey(publicKey)

	return base64.StdEncoding.EncodeToString(publicKeyData)
}

func UnMarshalPublicKey(publicKeyStr string) (*rsa.PublicKey, error) {

	publicKeyData, err := base64.StdEncoding.DecodeString(publicKeyStr)

	if err != nil {
		return nil, err
	}

	publicKey, err1 := x509.ParsePKCS1PublicKey(publicKeyData)

	return publicKey, err1
}

func PreparePublicKey(publicKeyValue string) (*rsa.PublicKey, error) {

	publicKeyStr, errPublicDecrypt := DecryptText(publicKeyValue)

	if errPublicDecrypt != nil {
		return nil, errPublicDecrypt
	}

	publicKey, errPublicKey := UnMarshalPublicKey(publicKeyStr)

	if errPublicKey != nil {
		return nil, errPublicKey
	}

	return publicKey, nil
}

func PreparePrivateKey(privateKeyValue string) (*rsa.PrivateKey, error) {

	privateKeyStr, errPrivateDecrypt := DecryptText(privateKeyValue)

	if errPrivateDecrypt != nil {
		return nil, errPrivateDecrypt
	}

	privateKey, errPrivateKey := UnMarshalPrivateKey(privateKeyStr)

	if errPrivateKey != nil {
		return nil, errPrivateKey
	}

	return privateKey, nil
}

func RSAEncrypt(secretMessage, labelMessage string, key *rsa.PublicKey) (string, error) {
	label := []byte(labelMessage)
	rng := rand.Reader
	ciphertext, err := rsa.EncryptOAEP(sha256.New(), rng, key, []byte(secretMessage), label)

	return base64.StdEncoding.EncodeToString(ciphertext), err
}

func RSADecrypt(cipherText, labelMessage string, privKey *rsa.PrivateKey) (string, error) {
	ct, _ := base64.StdEncoding.DecodeString(cipherText)
	label := []byte(labelMessage)
	rng := rand.Reader
	plaintext, err := rsa.DecryptOAEP(sha256.New(), rng, privKey, ct, label)

	return string(plaintext), err
}
