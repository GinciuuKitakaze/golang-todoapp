package auth_transport_http

import (
	"net/http"

	core_logger "github.com/GinciuuKitakaze/golang-todoapp/internal/core/logger"
	core_http_request "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/request"
	core_http_response "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/response"
	auth_service "github.com/GinciuuKitakaze/golang-todoapp/internal/features/auth/service"
)

type LoginRequest struct {
	Email    string `json:"email" validate:"required,min=3,max=100"  example:"vladislav@google.com"`
	Password string `json:"password" validate:"required,min=10,max=64" example:"Qwe@rty1uiop"`
}

type LoginDTOResponse struct {
	Token string `json:"token"`
}

func loginDTOFromService(
	loginResult auth_service.LoginResult,
) LoginDTOResponse {
	return LoginDTOResponse{
		Token: loginResult.Token,
	}
}

// login   godoc
// @Summary     Получить токен пользователя
// @Description Получить новый токен пользователя в системе
// @Tags        auth
// @Accept      json
// @Produce     json
// @Param       request body LoginRequest true "LoginRequest тело запроса"
// @Success     200     {object} LoginDTOResponse "Токен пользователя"
// @Failure     400     {object} core_http_response.ErroResponse "Bad request"
// @Failure     500     {object} core_http_response.ErroResponse "Internal server error"
// @Router      /login [post]
func (h *AuthHTTPHandler) Login(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	var request LoginRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")

		return
	}

	loginInput := serviceFromDTO(request)

	loginResult, err := h.authService.Login(ctx, loginInput)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to login")

		return
	}
	response := loginDTOFromService(loginResult)

	responseHandler.JSONResponse(response, http.StatusOK)
}

func serviceFromDTO(dto LoginRequest) auth_service.LoginInput {
	return auth_service.NewLoginInput(dto.Email, dto.Password)
}
