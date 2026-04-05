package login

type request struct {
	Email    string `json:"email" example:"user@example.com"`
	Password string `json:"password" example:"mypassword123"`
}
