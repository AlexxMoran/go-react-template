package app

import (
	"context"
	"testing"

	"github.com/yourorg/goapp/internal/authz"
	"github.com/yourorg/goapp/internal/user/userapi"
)

type testRefreshTokenStore struct{ revoked []string }

func (s *testRefreshTokenStore) RevokeRefreshToken(_ context.Context, token string) error {
	s.revoked = append(s.revoked, token)
	return nil
}

type testUserReader struct{ requestedID int64 }

func (r *testUserReader) GetByID(_ context.Context, id int64) (userapi.User, error) {
	r.requestedID = id
	return userapi.User{ID: id}, nil
}

func TestLogoutRevokesOnlyAPresentedToken(t *testing.T) {
	store := &testRefreshTokenStore{}
	if err := Logout(context.Background(), store, ""); err != nil {
		t.Fatalf("Logout(empty) error = %v", err)
	}
	if err := Logout(context.Background(), store, "refresh"); err != nil {
		t.Fatalf("Logout() error = %v", err)
	}
	if len(store.revoked) != 1 || store.revoked[0] != "refresh" {
		t.Fatalf("revoked = %v, want only the presented token", store.revoked)
	}
}

func TestGetMeReadsTheActorsOwnUser(t *testing.T) {
	users := &testUserReader{}
	user, err := GetMe(context.Background(), users, authz.Actor{ID: 7})
	if err != nil || user.ID != 7 || users.requestedID != 7 {
		t.Fatalf("GetMe() = %+v, %v; requested %d", user, err, users.requestedID)
	}
}
