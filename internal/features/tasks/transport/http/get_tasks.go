package tasks_transport_http

import (
	"fmt"
	"net/http"

	core_context "github.com/GinciuuKitakaze/golang-todoapp/internal/core/context"
	core_errors "github.com/GinciuuKitakaze/golang-todoapp/internal/core/errors"
	core_logger "github.com/GinciuuKitakaze/golang-todoapp/internal/core/logger"
	core_http_request "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/request"
	core_http_response "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/response"
)

type GetTasksResponse []TaskDTOResponse

// GetTasks     godoc
// @Summary     Список задач
// @Description Просмотр списка задач с опциональной пагинацией и/или фильтрацией по ID автора задачи
// @Tags        tasks
// @Produce     json
// @Param       user_id query    int false "Фильтрация задач по ID автора"
// @Param       limit   query    int false "Размер страницы с задачами"
// @Param       offset  query    int false "Смещение страницы с задачами"
// @Success     200     {object} GetTasksResponse                "Список задач"
// @Failure     400     {object} core_http_response.ErroResponse "Bad request"
// @Failure     500     {object} core_http_response.ErroResponse "Internal server error"
// @Router      /tasks [get]
func (h *TasksHTTPHandler) GetTasks(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)
	authorUserID, ok := core_context.UserIDFromContext(ctx)
	if !ok {
		responseHandler.ErrorResponse(core_errors.ErrUserIDNotFound, "user ID missing in request context")
		return
	}

	limit, offset, err := getLimitOffsetQueryParams(r)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get userID/limit/offset query params",
		)

		return
	}

	tasksDomains, err := h.taskService.GetTasks(ctx, authorUserID, limit, offset)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get tasks",
		)

		return
	}

	response := GetTasksResponse(taskDTOsFromDomains(tasksDomains))

	responseHandler.JSONResponse(response, http.StatusOK)

}

func getLimitOffsetQueryParams(r *http.Request) (*int, *int, error) {
	const (
		userIDQueryParamKey = "user_id"
		limitQueryParamKey  = "limit"
		offsetQueryParamKey = "offset"
	)

	//userID, err := core_http_request.GetIntQueryParam(r, userIDQueryParamKey)
	//if err != nil {
	//	return nil, nil, nil, fmt.Errorf("get 'user_id' query param: %w", err)
	//}

	limit, err := core_http_request.GetIntQueryParam(r, limitQueryParamKey)
	if err != nil {
		return nil, nil, fmt.Errorf("get 'limit' query param: %w", err)
	}

	offset, err := core_http_request.GetIntQueryParam(r, offsetQueryParamKey)
	if err != nil {
		return nil, nil, fmt.Errorf("get 'offset' query param: %w", err)
	}

	return limit, offset, nil
}
