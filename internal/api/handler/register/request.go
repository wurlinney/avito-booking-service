package register

type request struct {
	Email    string `json:"email" example:"user@example.com"`
	Password string `json:"password" example:"mypassword123"`
	Role     string `json:"role" example:"user" enums:"admin,user"`
}
