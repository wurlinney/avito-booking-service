package refresh

type response struct {
	Token        string `json:"token"`
	RefreshToken string `json:"refreshToken"`
}
