package main

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"github.com/joho/godotenv"
	"log"
	"roomres/utils"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	CheckError(err)

	publicKey := privateKey.PublicKey
	secretMessage := "This is super! secret message!ddddd"

	encryptedMessage := RSA_OAEP_Encrypt(secretMessage, publicKey)

	fmt.Println("Cipher Text:", encryptedMessage)

	RSA_OAEP_Decrypt(encryptedMessage, *privateKey)

	privateKeyData := x509.MarshalPKCS1PrivateKey(privateKey)
	privateKeyDataStr := base64.StdEncoding.EncodeToString(privateKeyData)
	fmt.Println(privateKeyDataStr)

	privateKeyData1, _ := base64.StdEncoding.DecodeString(privateKeyDataStr)

	fmt.Println(bytes.Compare(privateKeyData, privateKeyData1))

	privateKey1, err := x509.ParsePKCS1PrivateKey(privateKeyData1)

	RSA_OAEP_Decrypt(encryptedMessage, *privateKey1)

	k1, k2, e := utils.PrepareNewKeys()

	fmt.Println(e)
	fmt.Println(">", k1, "<")
	fmt.Println(">", k2, "<")

	fmt.Println(utils.DecryptText("9fe138db495ad07b2b97a2c75898fa5ce3a109bf758c7689c541593c84819e9f6cbf13aca95a8d16177b19c3af89a050786350145087e8ee3f6e641335ee203c1086420396b17a3e62e099b6695db6d4df81ecb4a4efbc2c5e5003d67d5f3320dfbd3d9089bb0dd182cad9093ca650c35c73bc7a44fbf2a235e246b79023233670faeb38a1b417d68359af0d5afed4e5abf44ff8a83b94676d59fa958ac3e6501a9224728cab678b84afd766d1bddf63fb568f1b7ff102ab56fe0cf8e3fce008567b955e4087264705c72b3ce60465c9ce1b7b6522780751928ef98694eaf3117fde365f48a077162b20fb195101708c2dcc9b7456af2a51b54e6755ae6997b26bdf00451181c83633a62adc45a5d824c5e4f85a853326f0a446b1d52870eb408b0efb39d4f7c600cd7fa053e0664b39b71d69f2f0355db38db218844b3678fad874dd03cb10c5ce728aabcedf421edcfa373cc589dab7cb50e5340146c13fb5f4589ab1eabd85ab3b9d1ec4d95ced88266f7f4db867605208cacf240ba0063bafa7d5963e69b7e3400ced10049be16fc8d3b05c89236fda37152a33949c72ff35c4b8eeb45b67144fdc089db99854a83ad85add478532a33e75f07666c65454009d38060873672b8a6fefa60ccc2bfd730c6e36c3de0af4140c05d8d0319dd3defda03192039a8da09b217e021a8923"))
}

func CheckError(e error) {
	if e != nil {
		fmt.Println(e.Error)
	}
}

func RSA_OAEP_Encrypt(secretMessage string, key rsa.PublicKey) string {
	label := []byte("OAEP Encrypted")
	rng := rand.Reader
	ciphertext, err := rsa.EncryptOAEP(sha256.New(), rng, &key, []byte(secretMessage), label)
	CheckError(err)
	return base64.StdEncoding.EncodeToString(ciphertext)
}

func RSA_OAEP_Decrypt(cipherText string, privKey rsa.PrivateKey) string {
	ct, _ := base64.StdEncoding.DecodeString(cipherText)
	label := []byte("OAEP Encrypted")
	rng := rand.Reader
	plaintext, err := rsa.DecryptOAEP(sha256.New(), rng, &privKey, ct, label)
	CheckError(err)
	fmt.Println("Plaintext:", string(plaintext))
	return string(plaintext)
}
