package models

// RegisterRequest é o que chega no POST /register.
// Tem Password em claro porque é a entrada do cadastro — quem gera o hash é o servidor.
type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// LoginRequest é o que chega no POST /login.
// Repara: NÃO tem Name. Login não pede nome — só email + senha.
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
