package domain

import (
	"errors"
	"testing"
	"time"
)

func TestAccountCanSignIn(t *testing.T) {
	deletedAt := time.Now()
	for _, tc := range []struct {
		name    string
		account Account
		want    error
	}{
		{name: "active", account: Account{IsActive: true}},
		{name: "inactive", account: Account{}, want: ErrInactiveUser},
		{name: "deleted", account: Account{IsActive: true, DeletedAt: &deletedAt}, want: ErrInactiveUser},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.account.CanSignIn(); !errors.Is(err, tc.want) {
				t.Fatalf("CanSignIn() error = %v, want %v", err, tc.want)
			}
		})
	}
}
