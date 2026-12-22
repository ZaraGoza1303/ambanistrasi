package helper

import "golang.org/x/crypto/bcrypt"

func GenerateHashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hash), nil
}

func ComparePassword(existsPass string, providePass string) (bool, error) {
	if err := bcrypt.CompareHashAndPassword([]byte(existsPass), []byte(providePass)); err != nil {
		return false, err
	}

	return true, nil
}
