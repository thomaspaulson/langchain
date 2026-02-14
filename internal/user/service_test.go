package user

import (
	"context"
	"testing"
)

func TestService_CreateAndGet(t *testing.T) {
	svc := NewService(NewInMemoryRepository())

	created, err := svc.Create(context.Background(), User{Name: "Jane", Email: "jane@example.com"})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if created.ID == 0 {
		t.Fatalf("expected assigned ID")
	}

	fetched, err := svc.GetByID(context.Background(), created.ID)
	if err != nil {
		t.Fatalf("GetByID() error = %v", err)
	}

	if fetched.Email != "jane@example.com" {
		t.Fatalf("unexpected email: %s", fetched.Email)
	}
}

func TestService_ValidateUser(t *testing.T) {
	svc := NewService(NewInMemoryRepository())

	if _, err := svc.Create(context.Background(), User{}); err != ErrInvalidUser {
		t.Fatalf("expected ErrInvalidUser, got %v", err)
	}
}
