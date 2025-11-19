package utils

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net/url"
	"strconv"
	"strings"
)

func GenerateUrlParams(params [][]string) string {

	var paramUri bytes.Buffer

	for _, values := range params {

		if paramUri.Len() > 0 {
			paramUri.WriteString("&")
		}

		paramUri.WriteString(values[0])
		paramUri.WriteString("=")
		paramUri.WriteString(url.QueryEscape(values[1]))
	}

	return paramUri.String()
}

func Nl2br(value string) string {
	return strings.Replace(value, "\n", "<br />", -1)
}

func MakeWordsCapital(value string) string {

	newvalue := value

	for true {

		if strings.Index(newvalue, "  ") >= 0 {
			newvalue = strings.Replace(newvalue, "  ", " ", -1)
		} else {
			break
		}
	}

	items := strings.Split(strings.Trim(newvalue, " "), " ")

	res := ""

	for i, item := range items {

		if item == "" {
			continue
		}

		res += strings.ToUpper(item[0:1])

		if len(item) > 1 {
			res += item[1:len(item)]
		}

		if i < len(items)-1 {

			res += " "
		}
	}

	return res
}

func StringsEqualIgnoreCase(value1, value2 string) bool {

	return strings.ToUpper(value1) == strings.ToUpper(value2)
}

func ConvertStringToInt(s string) int {
	r, _ := strconv.Atoi(s)
	return r
}

func ConvertStringToInt64(s string) int64 {
	r, _ := strconv.ParseInt(s, 10, 64)
	return r
}

func ConvertStringToFloat32(s string) float32 {
	r, _ := strconv.ParseFloat(s, 32)
	return float32(r)
}

func ConvertStringToFloat32WithNormalisation(s string) float32 {
	s = strings.Replace(s, ",", "", -1)
	r, _ := strconv.ParseFloat(s, 32)
	return float32(r)
}

func StringFloatNormalisation(value string) string {
	return strings.Replace(value, ",", "", -1)
}

func ConvertIntToString(s int) string {
	return strconv.Itoa(s)
}

func ConvertInt64ToString(s int64) string {
	return fmt.Sprintf("%d", s)
}

func ConvertFloat32ToString(s float32) string {
	return fmt.Sprintf("%f", s)
}

func ConvertFloat32ToString_2points(s float32) string {
	return fmt.Sprintf("%.2f", s)
}

func ConvertFloat32ToString_1(s float32) string {
	return fmt.Sprintf("%.1f", s)
}

func ConvertDec2Float32ToString(s float32) string {

	return fmt.Sprintf("%g", s)
}

func ConvertArrayToString(value string) string {
	var strArray []string
	err := json.Unmarshal([]byte(value), &strArray)
	if err != nil {
		return ""
	}

	return strings.Join(strArray, ",")
}

func GenerateRandomString(n int) (string, error) {
	const letters = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz-"
	ret := make([]byte, n)
	for i := 0; i < n; i++ {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
		if err != nil {
			return "", err
		}
		ret[i] = letters[num.Int64()]
	}

	return string(ret), nil
}

func GetCurrencySignFromCurrencyCode(code string) string {
	switch code {
	case "INR":
		return "₹"
	default:
		return "$"
	}
}
