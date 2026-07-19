package password

import (
	"golang.org/x/crypto/bcrypt"
)

// Hash returns the bcrypt hash of the given password
func Hash(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// Compare verifies if a password matches a given hash
func Compare(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
