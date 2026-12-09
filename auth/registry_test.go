package auth_test

import (
	"net/http"
	"testing"

	"github.com/PassportGo/PassportGo/auth"
	"github.com/PassportGo/PassportGo/models"
)

type fakeStrategy struct{ name string }

func (f fakeStrategy) Name() string { return f.name }
func (fakeStrategy) Authenticate(r *http.Request) (*models.User, error) {
	return &models.User{Name: "teste"}, nil
}

func TestRegistry(t *testing.T) {
	rg := auth.NewRegistry()

	if err := rg.Use(fakeStrategy{"local"}); err != nil {
		t.Fatalf("Use #1: esperava nil, veio: %v", err)
	}
	if err := rg.Use(fakeStrategy{"local"}); err == nil {
		t.Fatal("Use #2: esperava erro de duplicata, veio nil")
	}
	if s, ok := rg.Get("local"); !ok || s.Name() != "local" {
		t.Fatal("Get('local'): esperava achar")
	}
	if _, ok := rg.Get("google"); ok {
		t.Fatal("Get('google'): esperava NAO achar")
	}
}
