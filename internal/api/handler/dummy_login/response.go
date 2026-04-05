package dummy_login

// response - тело ответа POST /dummyLogin.
type response struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refreshToken"`
}
