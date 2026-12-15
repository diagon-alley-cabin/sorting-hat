package responses

type SignInResponse struct {
	AccessToken                      string        `json:"accessToken"`
	RefreshToken                     string        `json:"refreshToken"`
	AccessTokenExpiredTimeInSeconds  uint64        `json:"accessTokenExpiredTimeInSeconds"`
	RefreshTokenExpiredTimeInSeconds uint64        `json:"refreshTokenExpiredTimeInSeconds"`
	User                             *UserResponse `json:"user"`
}

type UserResponse struct {
	ID          uint   `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
}
