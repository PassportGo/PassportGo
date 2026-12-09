package auth

import (
	"errors"
	"strings"

	"github.com/PassportGo/PassportGo/models"
)

func ValidateRegister(req models.RegisterRequest) error {
	name := strings.TrimSpace(req.Name)
	email := strings.TrimSpace(req.Email)

	if len(name) < 3 {
		return errors.New("Nome Invalido")
	}
	if !strings.Contains(email, "@") {
		return errors.New("Email Invalido")
	}

	// NIST 800-63B: mínimo 8 caracteres
	if len(req.Password) < 8 {
		return errors.New("Senha deve ter no minimo 8 caracteres")
	}
	// teto defensivo contra DoS (Argon2 é caro; não deixe o cliente mandar 10 MB de senha)
	if len(req.Password) > 1024 {
		return errors.New("Senha muito longa")
	}
	return nil
}
