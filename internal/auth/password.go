package auth

import (
	"errors"

	"golang.org/x/crypto/bcrypt"
)

// ErrPasswordMismatch é o único erro exposto na comparação de senha — genérico
// de propósito, para não distinguir "usuário inexistente" de "senha errada".
var ErrPasswordMismatch = errors.New("password mismatch")

// HashPassword (ex01): nunca guardamos a senha; guardamos um hash bcrypt.
func HashPassword(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// ComparePassword (ex01): confere a senha contra o hash guardado.
func ComparePassword(hash, plain string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)); err != nil {
		return ErrPasswordMismatch
	}
	return nil
}
