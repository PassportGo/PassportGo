package auth_test

import (
	"testing"

	"github.com/PassportGo/PassportGo/auth"
)

func TestHashPassword_VerifyCorreta(t *testing.T) {
	hash, err := auth.HashPassword("minhaSenha123")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}

	ok, err := auth.VerifyPassword("minhaSenha123", hash)
	if err != nil {
		t.Fatalf("VerifyPassword: %v", err)
	}
	if !ok {
		t.Fatal("esperava senha correta → true")
	}
}

func TestHashPassword_VerifyErrada(t *testing.T) {
	hash, _ := auth.HashPassword("minhaSenha123")

	ok, err := auth.VerifyPassword("senhaErrada", hash)
	if err != nil {
		t.Fatalf("VerifyPassword: %v", err)
	}
	if ok {
		t.Fatal("esperava senha errada → false")
	}
}

func TestHashPassword_SaltDiferente(t *testing.T) {
	h1, _ := auth.HashPassword("mesmaSenha")
	h2, _ := auth.HashPassword("mesmaSenha")

	if h1 == h2 {
		t.Fatal("dois hashes da mesma senha NÃO podem ser iguais (salt aleatório)")
	}
}
