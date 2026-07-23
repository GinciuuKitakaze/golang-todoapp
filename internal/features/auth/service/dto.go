package auth_service

type LoginInput struct {
	FullName string
	Password string
}

func NewLoginInput(
	fullname string,
	password string,
) LoginInput {
	return LoginInput{
		FullName: fullname,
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
