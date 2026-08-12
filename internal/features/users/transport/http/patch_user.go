package users_transport_http

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/GinciuuKitakaze/golang-todoapp/internal/core/domain"
	core_logger "github.com/GinciuuKitakaze/golang-todoapp/internal/core/logger"
	core_http_request "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/request"
	core_http_response "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/response"
	core_http_types "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/types"
)

type PatchUserRequest struct {
	FullName    core_http_types.Nullable[string] `json:"full_name"    swaggertype:"string" example:"Максим Максимович"`
	PhoneNumber core_http_types.Nullable[string] `json:"phone_number" swaggertype:"string" example:"+71112223344"`
	Password    core_http_types.Nullable[string] `json:"password"     swaggertype:"string" example:"Qwe@rty1uiop"`
	Email       core_http_types.Nullable[string] `json:"email"        swaggertype:"string" example:"vladislav@google.com"`
}

func (r *PatchUserRequest) Validate() error {
	if r.FullName.Set {
		if r.FullName.Value == nil {
			return fmt.Errorf("`FullName` can`t be NULL")
		}

		fullNameLen := len([]rune(*r.FullName.Value))
		if fullNameLen < 3 || fullNameLen > 100 {
			return fmt.Errorf("`FullName` must be between 3 and 100 symbols")
		}
	}

	if r.PhoneNumber.Set {
		if r.PhoneNumber.Value != nil {
			phoneNumberLen := len([]rune(*r.PhoneNumber.Value))
			if phoneNumberLen < 10 || phoneNumberLen > 15 {
				return fmt.Errorf("`PhoneNumber` must be between 10 and 15 symbols")
			}

			if !strings.HasPrefix(*r.PhoneNumber.Value, "+") {
				return fmt.Errorf("`PhoneNumber` must startswith '+' symbol")
			}
		}
	}

	if r.Password.Set {
		if r.Password.Value == nil {
			return fmt.Errorf("`Password` can`t be NULL")
		}
		passwordLen := len([]rune(*r.Password.Value))
		if passwordLen == 0 {
			return fmt.Errorf("`Password` cannot be empty")
		}
	}

	if r.Email.Set {
		if r.Email.Value == nil {
			return fmt.Errorf("`Email` can`t be NULL")
		}
		emailLen := len([]rune(*r.Email.Value))
		if emailLen == 0 {
			return fmt.Errorf("`Email` cannot be empty")
		}
	}

	return nil
}

type PatchUserResponse UserDTOResponse

// PatchUser    godoc
// @Summary     Изменение пользователя
// @Description Изменение информации об уже существующем в системе пользователе
// @Description ### Логика обновления полей (Three-state logic):
// @Description 1. **Поле не передано**: `phone_number` игнорируется, значение в БД не меняется
// @Description 2. **Явно передано значение**: `"phone_number": "+71112223344"` - устанавливается номер телефона в БД
// @Description 3. **Передан null**: `"phone_number": null` - очищает поле в БД (set to NULL)
// @Description Ограничения: `full_name` не может быть выставлен как null
// @Tags        users
// @Accept      json
// @Produce     json
// @Param       id path int true "ID изменяемого пользователя"
// @Param       request body PatchUserRequest true "PatchUser тело запроса"
// @Success     200     {object} PatchUserResponse "Успешно изменённый пользователь"
// @Failure     400     {object} core_http_response.ErroResponse "Bad request"
// @Failure     404     {object} core_http_response.ErroResponse "User not found"
// @Failure     409     {object} core_http_response.ErroResponse "Conflict"
// @Failure     500     {object} core_http_response.ErroResponse "Internal server error"
// @Router      /users/{id} [patch]
func (h *UsersHTTPHandler) PatchUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHanlder := core_http_response.NewHTTPResponseHandler(log, rw)

	userID, err := core_http_request.GetIntPathValue(r, "id")
	if err != nil {
		responseHanlder.ErrorResponse(
			err,
			"failed to get userID path value",
		)

		return
	}

	var request PatchUserRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHanlder.ErrorResponse(
			err,
			"failed to decode and validate HTTP request",
		)

		return
	}

	userPatch := userPatchFromRequest(request)

	var passwordPtr *string
	if request.Password.Set {
		passwordPtr = request.Password.Value
	}

	userDomain, err := h.userService.PatchUser(ctx, userID, userPatch, passwordPtr)
	if err != nil {
		responseHanlder.ErrorResponse(
			err,
			"failed to patch user",
		)

		return
	}

	response := PatchUserResponse(userDTOFromDomain(userDomain))

	responseHanlder.JSONResponse(response, http.StatusOK)
	/*
	   log.Debug(

	   	fmt.Sprintf(
	   		"PatchUserRequest fields:\nFullName: '%v'\nPhoneNumber: '%v'",
	   		request.FullName,
	   		request.PhoneNumber,
	   	),

	   )
	*/
}

func userPatchFromRequest(request PatchUserRequest) domain.UserPatch {
	return domain.NewUserPatch(
		request.FullName.ToDomain(),
		request.PhoneNumber.ToDomain(),
		request.Email.ToDomain(),
	)
}
