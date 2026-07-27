package auth_transport_http

import (
	"context"
	"net/http"

	"github.com/GinciuuKitakaze/golang-todoapp/internal/core/domain"
	core_http_server "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/server"
	auth_service "github.com/GinciuuKitakaze/golang-todoapp/internal/features/auth/service"
)

type AuthHTTPHandler struct {
	authService AuthService
}

type AuthService interface {
	Login(
		ctx context.Context,
		login auth_service.LoginInput,
	) (auth_service.LoginResult, error)

	Register(
		ctx context.Context,
		user domain.User,
		password string,
	) (domain.User, error)
}

func NewAuthHTTPHandler(
	authService AuthService,
) *AuthHTTPHandler {
	return &AuthHTTPHandler{
		authService: authService,
	}
}

func (h *AuthHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/login",
			Handler: h.Login,
		},
		{
			Method:  http.MethodPost,
			Path:    "/register",
			Handler: h.Register,
		},
	}
}
