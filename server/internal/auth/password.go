package auth

import "github.com/alexedwards/argon2id"

func HashPassword(pw string) (string, error) {
	return argon2id.CreateHash(pw, argon2id.DefaultParams)
}

func CheckPassword(pw string, hash string) bool {
	matched, err := argon2id.ComparePasswordAndHash(pw, hash)
	return err == nil && matched
}
