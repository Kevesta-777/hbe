package utils

import "golang.org/x/crypto/bcrypt"

func BcryptPasswordHashDefault(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

