package users_transport_http

import (
	"net/http"

	core_context "github.com/GinciuuKitakaze/golang-todoapp/internal/core/context"
	core_errors "github.com/GinciuuKitakaze/golang-todoapp/internal/core/errors"
	core_logger "github.com/GinciuuKitakaze/golang-todoapp/internal/core/logger"
	core_http_request "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/request"
	core_http_response "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/response"
)

// DeleteUser   godoc
// @Summary     Удаление пользователя
// @Description Удаление существующего в системе пользователя по его ID
// @Tags        users
// @Param       id path int true "ID удаляемого пользователя"
// @Success     204     "Успешное удаление пользователя"
// @Failure     400     {object} core_http_response.ErroResponse "Bad request"
// @Failure     404     {object} core_http_response.ErroResponse "User not found"
// @Failure     500     {object} core_http_response.ErroResponse "Internal server error"
// @Router      /users/{id} [delete]
func (h *UsersHTTPHandler) DeleteUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)
	authorUserID, ok := core_context.UserIDFromContext(ctx)
	if !ok {
		responseHandler.ErrorResponse(core_errors.ErrUserIDNotFound, "user ID missing in request context")
		return
	}

	userID, err := core_http_request.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get userID path value",
		)

		return
	}

	if authorUserID != userID {
		responseHandler.ErrorResponse(core_errors.ErrForbidden, "you can only delete your own profile")
		return
	}

	if err := h.userService.DeleteUser(ctx, userID); err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to delete user",
		)

		return
	}

	responseHandler.NoContentResponse()
}
