package utils

import "golang.org/x/crypto/bcrypt"

func Hash(password string) (string, error) {
	passwordBytes := []byte(password)
	hashedPasswordBytes, err := bcrypt.GenerateFromPassword(passwordBytes, bcrypt.DefaultCost)
	hashedPassword := string(hashedPasswordBytes)
	return hashedPassword, err
}
