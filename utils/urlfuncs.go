package utils

import (
	"net/url"
	"strings"
)

func UrlEncode(value string) string {

	//return (url.URL{Path: value}).String()
	return url.QueryEscape(value)
}


func MakeUrlSecure(originalUrl string) string {
	return strings.Replace(strings.ToLower(originalUrl),"http:",  "https:", 1)
}