package dummy_login

// request - тело запроса POST /dummyLogin.
type request struct {
	Role string `json:"role" example:"admin" enums:"admin,user"`
}
