package auth_transport_http

import (
	"net/http"

	"github.com/GinciuuKitakaze/golang-todoapp/internal/core/domain"
	core_logger "github.com/GinciuuKitakaze/golang-todoapp/internal/core/logger"
	core_http_request "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/request"
	core_http_response "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/response"
)

type CreateUserRequest struct {
	FullName    string  `json:"full_name" validate:"required,min=3,max=100"`
	PhoneNumber *string `json:"phone_number" validate:"omitempty,min=10,max=15,startswith=+"`
	Password    string  `json:"password" validate:"required,min=10,max=64"`
	Email       string  `json:"email" validate:"required,min=3,max=100"`
}

type UserDTOResponse struct {
	ID      int
	Version int

	FullName    string
	PhoneNumber *string
	Email       string
}

// register   godoc
// @Summary     Создать пользователя
// @Description Создать нового пользователя в системе
// @Tags        auth
// @Accept      json
// @Produce     json
// @Param       request body CreateUserRequest true "CreateUserRequest тело запроса"
// @Success     201     {object} UserDTOResponse "Успешно созданный пользователь"
// @Failure     400     {object} core_http_response.ErroResponse "Bad request"
// @Failure     500     {object} core_http_response.ErroResponse "Internal server error"
// @Router      /register [post]
func (h *AuthHTTPHandler) Register(w http.ResponseWriter, r *http.Request) {
	//1. Перед всем получить логер
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	//2. Прочитать json и валидация json
	var request CreateUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")

		return
	}

	userDomain := domainFromDTO(request)

	//3. Вызвать сервис userDomain, err := h.authService.Register()
	userDomain, err := h.authService.Register(ctx, userDomain, request.Password)
	if err != nil {
		responseHandler.ErrorResponse(err, "error register")
		return
	}

	//4. Преобразовать домменную сущность в сущность ответа
	userResponse := userDTOFromDomain(userDomain)

	//5. Выдать ответ responseHandler.Json()
	responseHandler.JSONResponse(userResponse, http.StatusOK)

}

func domainFromDTO(dto CreateUserRequest) domain.User {
	return domain.NewUserUnitialized(dto.FullName, dto.PhoneNumber, "", dto.Email)
}

func userDTOFromDomain(user domain.User) UserDTOResponse {
	return UserDTOResponse{
		ID:          user.ID,
		Version:     user.Version,
		FullName:    user.FullName,
		PhoneNumber: user.PhoneNumber,
		Email:       user.Email,
	}
}
