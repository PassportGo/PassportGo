package auth

// ProviderConfig são as credenciais e URLs que o consumidor fornece
// para cada provedor OAuth. A Config da App usa esse tipo.
//
// Não há env vars nem defaults: o consumidor passa explicitamente.
type ProviderConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string   // ex: http://localhost:8080/oauth/github/callback
	Scopes       []string // opcional; se vazio, cada provider usa o default dele
}

//Provedores Externos
