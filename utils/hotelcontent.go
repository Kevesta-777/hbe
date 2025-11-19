package utils

import "strings"

func GetPropertyLocation(description string) string {
	var propertyStr string
	stringSlice := strings.Split(description, `<p><b>`)
	if len(stringSlice) > 1 {
		propertyStr = "<p><b>" + stringSlice[1]

	} else {
		propertyStr = ""
	}

	return propertyStr
}
