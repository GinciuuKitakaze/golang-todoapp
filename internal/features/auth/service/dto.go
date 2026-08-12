package auth_service

type LoginInput struct {
	Email    string
	Password string
}

func NewLoginInput(
	email string,
	password string,
) LoginInput {
	return LoginInput{
		Email:    email,
		Password: password,
	}
}

type LoginResult struct {
	Token string
	//RefreshToken string
}

func NewLoginResult(
	token string,
) LoginResult {
	return LoginResult{
		Token: token,
	}
}
