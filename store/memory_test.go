package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/PassportGo/PassportGo/models"
	"github.com/PassportGo/PassportGo/store"
)

func TestMemoryStore_SaveFind(t *testing.T) {
	s := store.NewMemoryStore()
	ctx := context.Background()

	err := s.Save(ctx, models.User{
		Name: "Joao", Email: "joao@x.com", PasswordHash: "$argon2id$fake",
	})
	if err != nil {
		t.Fatalf("Save: %v", err)
	}

	got, err := s.FindByEmail(ctx, "joao@x.com")
	if err != nil {
		t.Fatalf("FindByEmail: %v", err)
	}
	if got.Name != "Joao" || got.PasswordHash != "$argon2id$fake" {
		t.Fatalf("usuario diferente: %+v", got)
	}
}

func TestMemoryStore_EmailCaseInsensitive(t *testing.T) {
	s := store.NewMemoryStore()
	ctx := context.Background()

	_ = s.Save(ctx, models.User{Name: "Joao", Email: "Joao@X.com"})

	got, err := s.FindByEmail(ctx, "joao@x.com")
	if err != nil {
		t.Fatalf("esperava achar com minusculo: %v", err)
	}
	if got.Email != "joao@x.com" {
		t.Fatalf("email deveria estar normalizado, veio: %s", got.Email)
	}
}

func TestMemoryStore_Duplicado(t *testing.T) {
	s := store.NewMemoryStore()
	ctx := context.Background()

	_ = s.Save(ctx, models.User{Name: "A", Email: "a@x.com"})
	err := s.Save(ctx, models.User{Name: "B", Email: "a@x.com"})
	if !errors.Is(err, store.ErrEmailExists) {
		t.Fatalf("esperava ErrEmailExists, veio: %v", err)
	}
}

func TestMemoryStore_NaoEncontrado(t *testing.T) {
	s := store.NewMemoryStore()
	_, err := s.FindByEmail(context.Background(), "ninguem@x.com")
	if !errors.Is(err, store.ErrUserNotFound) {
		t.Fatalf("esperava ErrUserNotFound, veio: %v", err)
	}
}
