package users_transport_http

import (
	"context"
	"net/http"

	core_logger "github.com/GinciuuKitakaze/golang-todoapp/internal/core/logger"
	core_http_response "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/response"
)

func (h *UsersHTTPHandler) respondWithUser(
	ctx context.Context,
	userID int,
	rw http.ResponseWriter,
	log *core_logger.Logger,
	responseHandler *core_http_response.HTTPResponseHandler,
) {
	user, err := h.userService.GetUser(ctx, userID)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get user")
		return
	}

	response := GetUserResponse(userDTOFromDomain(user))
	responseHandler.JSONResponse(response, http.StatusOK)
}
