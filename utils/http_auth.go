package utils

import (
	"encoding/base64"
	"fmt"
)

func GetBasicAuthorizationHeader(userName, password string) string {

	return fmt.Sprintf("Basic %s", GetBasicAuthorizationToken(userName, password))
}

func GetBasicAuthorizationToken(userName, password string) string {

	return base64.StdEncoding.EncodeToString(
		[]byte(fmt.Sprintf("%s:%s", userName, password)),
	)
}
