package rapid

import (
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

const (
	AuthorizationToken_Prefix    = "EAN "
	AuthorizationToken_ApiKey    = "APIKey"
	AuthorizationToken_Signature = "Signature"
	AuthorizationToken_timestamp = "timestamp"
)

func GenerateAuthorizationSignature(apiKey, secret, timestamp string) (signature string) {

	hash := sha512.New()

	io.WriteString(hash, fmt.Sprintf("%s%s%s", apiKey, secret, timestamp))

	signature = hex.EncodeToString(hash.Sum(nil))

	return
}

func GenerateAuthorizationToken(apiKey, secret string) string {

	timestamp := strconv.FormatInt(time.Now().Unix(), 10)

	signature := GenerateAuthorizationSignature(apiKey, secret, timestamp)

	return AssembleAuthorizationToken(apiKey, signature, timestamp)
}

func AssembleAuthorizationToken(apiKey, signature, timestamp string) string {

	return fmt.Sprintf("%s%s=%s,%s=%s,%s=%s",
		AuthorizationToken_Prefix, AuthorizationToken_ApiKey, apiKey,
		AuthorizationToken_Signature, signature,
		AuthorizationToken_timestamp, timestamp)
}

func DisassembleAuthorizationToken(token string) (valid bool, apiKey, signature, timestamp string) {

	items := strings.Split(strings.TrimSpace(token), ",")

	if len(items) != 3 {
		return
	}

	var extractKeyValue = func(keyName string, index int) (bool, string) {

		subItems := strings.Split(items[index], "=")

		if len(subItems) == 2 && subItems[0] == keyName {
			return true, subItems[1]
		}

		return false, ""
	}

	if ok, value := extractKeyValue(fmt.Sprintf("%s%s", AuthorizationToken_Prefix, AuthorizationToken_ApiKey), 0); ok {
		apiKey = value
	} else {
		return
	}

	if ok, value := extractKeyValue(AuthorizationToken_Signature, 1); ok {
		signature = value
	} else {
		return
	}

	if ok, value := extractKeyValue(AuthorizationToken_timestamp, 2); ok {
		timestamp = value
	} else {
		return
	}

	valid = true
	return
}

func NewRapidSettings(data string) *RapidSettings {

	var rapidSettings RapidSettings

	err := json.Unmarshal([]byte(data), &rapidSettings)
	if err != nil {
		fmt.Printf("Error : rapid settings : %s, %s", data, err.Error())
	}

	return &rapidSettings
}
