package users_transport_http

import (
	"net/http"

	core_context "github.com/GinciuuKitakaze/golang-todoapp/internal/core/context"
	core_errors "github.com/GinciuuKitakaze/golang-todoapp/internal/core/errors"
	core_logger "github.com/GinciuuKitakaze/golang-todoapp/internal/core/logger"
	core_http_response "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/response"
)

// GetCurrentUser   godoc
// @Summary     Получить информацию о текущем пользователе
// @Description Возвращает данные пользователя, чей токен был передан в заголовке Authorization
// @Tags        users
// @Produce     json
// @Success     200     {object} GetUserResponse "Данные текущего пользователя"
// @Failure     401     {object} core_http_response.ErroResponse "Unauthorized"
// @Failure     404     {object} core_http_response.ErroResponse "User not found"
// @Failure     500     {object} core_http_response.ErroResponse "Internal server error"
// @Router      /users/me [get]
func (h *UsersHTTPHandler) GetCurrentUser(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)

	userID, ok := core_context.UserIDFromContext(ctx)
	if !ok {
		responseHandler.ErrorResponse(core_errors.ErrUserIDNotFound, "user ID missing in request context")
		return
	}

	h.respondWithUser(ctx, userID, rw, log, responseHandler)
}
