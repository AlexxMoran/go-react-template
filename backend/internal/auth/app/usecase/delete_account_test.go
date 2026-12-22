package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/platform/database"
)

type fakePasswordHasher struct{ valid bool }

func (h fakePasswordHasher) Hash(s string) (string, error) { return s, nil }
func (h fakePasswordHasher) Check(hash, _ string) bool     { return hash == "valid" && h.valid }

type deletionFake struct {
	calls               []string
	fail                string
	commitErr           error
	passwordOK, deleted bool
}

func (f *deletionFake) RunAccountDeletion(_ context.Context, _ int64, fn func(database.Tx, DeletingAccount) error) error {
	if err := fn(database.Tx{}, f); err != nil {
		return err
	}
	return f.commitErr
}
func (f *deletionFake) Deleted() bool { return f.deleted }
func (f *deletionFake) HashedPassword() string {
	f.calls = append(f.calls, "password")
	if f.passwordOK {
		return "valid"
	}
	return "invalid"
}

func (f *deletionFake) EraseIdentity(context.Context) error {
	f.calls = append(f.calls, "erase")
	if f.fail == "erase" {
		return errors.New("erase")
	}
	return nil
}

func TestDeleteAccount_OrderAndFailures(t *testing.T) {
	for _, tc := range []struct {
		name      string
		fake      deletionFake
		want      []string
		wantError bool
	}{
		{"wrong password", deletionFake{}, []string{"password"}, true},
		{"success", deletionFake{passwordOK: true}, []string{"password", "erase"}, false},
		{"already deleted", deletionFake{deleted: true}, nil, false},
		{"erase fails", deletionFake{passwordOK: true, fail: "erase"}, []string{"password", "erase"}, true},
		{"transaction fails", deletionFake{passwordOK: true, commitErr: errors.New("commit")}, []string{"password", "erase"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &tc.fake
			u := NewDeleteAccount(f, fakePasswordHasher{valid: f.passwordOK}, AccountDeletionModules{})
			err := u.Execute(context.Background(), DeleteAccountCommand{Actor: authz.Actor{ID: 1}, Password: "secret"})
			if (err != nil) != tc.wantError || !reflect.DeepEqual(f.calls, tc.want) {
				t.Fatalf("error=%v calls=%v want=%v", err, f.calls, tc.want)
			}
		})
	}
}
