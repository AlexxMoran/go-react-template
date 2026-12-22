package authz

import (
	"context"
	"testing"

	"github.com/yourorg/goapp/internal/apperror"
)

func TestRequireActor_ReturnsActorFromContext(t *testing.T) {
	want := Actor{ID: 7, Email: "driver@example.test", Role: RoleUser}

	got, err := RequireActor(WithActor(context.Background(), &want))
	if err != nil {
		t.Fatalf("RequireActor() error = %v", err)
	}
	if got != want {
		t.Fatalf("RequireActor() = %+v, want %+v", got, want)
	}
}

func TestRequireActor_ReturnsUnauthorizedWithoutActor(t *testing.T) {
	_, err := RequireActor(context.Background())
	appErr, ok := apperror.As(err)
	if !ok || appErr.MessageKey != "unauthorized" {
		t.Fatalf("error = %v, want unauthorized application error", err)
	}
}
