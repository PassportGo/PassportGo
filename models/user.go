package models




type User struct {
	Name         string `json:"name"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	Provider     string `json:"provider,omitempty"`
	ProviderID   string `json:"provider_id,omitempty"`
}



func PassUser() User {

	return User{
		Name:  "carlos",
		Email: "carlos@gmail.com",
	}

}
