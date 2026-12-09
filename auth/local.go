package auth

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/PassportGo/PassportGo/models"
	"github.com/PassportGo/PassportGo/store"
)

type LocalStrategy struct {
	Store store.UserStore // ← NOVO: precisa buscar o usuário
}

func (LocalStrategy) Name() string { return "local" }

func (s LocalStrategy) Authenticate(r *http.Request) (*models.User, error) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, ErrInvalidBody
	}

	if err := ValidateLogin(req); err != nil {
		return nil, err
	}

	// Busca o usuário — mas NÃO vaza se o email não existe
	stored, err := s.Store.FindByEmail(r.Context(), req.Email)
	if err != nil {
		// email não existe → mesma resposta de senha errada (defesa contra enumeração)
		return nil, ErrInvalidCredentials
	}

	ok, err := VerifyPassword(req.Password, stored.PasswordHash)
	if err != nil || !ok {
		return nil, ErrInvalidCredentials
	}

	// devolve o usuário SEM o hash (o json:"-" já protege, mas limpamos por higiene)
	stored.PasswordHash = ""
	return &stored, nil
}

// ValidateLogin é só o formato — regra de negócio separada do I/O.
func ValidateLogin(req models.LoginRequest) error {
	if req.Email == "" {
		return errors.New("Email obrigatorio")
	}
	if req.Password == "" {
		return errors.New("Senha obrigatoria")
	}
	return nil
}
