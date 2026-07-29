package tasks_transport_http

import (
	"net/http"

	core_context "github.com/GinciuuKitakaze/golang-todoapp/internal/core/context"
	core_errors "github.com/GinciuuKitakaze/golang-todoapp/internal/core/errors"
	core_logger "github.com/GinciuuKitakaze/golang-todoapp/internal/core/logger"
	core_http_request "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/request"
	core_http_response "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/response"
)

type GetTaskResponse TaskDTOResponse

// GetTask      godoc
// @Summary     Получение задачи
// @Description Получение конкретной задачи по её ID
// @Tags        tasks
// @Produce     json
// @Param       id path int true "ID получаемой задачи"
// @Success     200     {object} GetTaskResponse "Задача успешно найдена"
// @Failure     400     {object} core_http_response.ErroResponse "Bad request"
// @Failure     404     {object} core_http_response.ErroResponse "Task not found"
// @Failure     500     {object} core_http_response.ErroResponse "Internal server error"
// @Router      /tasks/{id} [get]
func (h *TasksHTTPHandler) GetTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, rw)
	authorUserID, ok := core_context.UserIDFromContext(ctx)
	if !ok {
		responseHandler.ErrorResponse(core_errors.ErrUserIDNotFound, "user ID missing in request context")
		return
	}

	taskID, err := core_http_request.GetIntPathValue(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get taskID path value",
		)

		return
	}

	taskDomain, err := h.taskService.GetTask(ctx, taskID, authorUserID)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to get task",
		)

		return
	}

	response := GetTaskResponse(taskDTOFromDomain(taskDomain))

	responseHandler.JSONResponse(response, http.StatusOK)
}
