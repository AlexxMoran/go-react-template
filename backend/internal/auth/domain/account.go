package domain

import (
	"errors"
	"time"
)

var ErrInactiveUser = errors.New("inactive user")

type Account struct {
	ID             int64
	Email          string
	Locale         string
	IsActive       bool
	DeletedAt      *time.Time
	HashedPassword string
}

func (a Account) CanSignIn() error {
	if a.DeletedAt != nil || !a.IsActive {
		return ErrInactiveUser
	}
	return nil
}
