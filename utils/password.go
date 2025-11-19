package utils

import "regexp"

const (
	PasswordErrorMessage = `The password must be at least 6 characters.</br>The password must include both upper and lower case letters.</br>The password must include at least one letter.`
)

func ValidatePassword(password string) bool {

	if len(password) < 6 {
		return false
	}

	if ok, _ := regexp.MatchString("([a-z]+)", password); !ok {
		return false
	}

	if ok, _ := regexp.MatchString("([A-Z]+)", password); !ok {
		return false
	}

	if ok, _ := regexp.MatchString("([0-9]+)", password); !ok {
		return false
	}

	return true
}
