package auth

import "github.com/yourorg/goapp/internal/auth/app/usecase"

type PasswordHasher struct{}

func (PasswordHasher) Hash(plaintext string) (string, error) { return HashPassword(plaintext) }
func (PasswordHasher) Check(hash, plaintext string) bool     { return CheckPassword(hash, plaintext) }

var _ usecase.PasswordHasher = PasswordHasher{}
