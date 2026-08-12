package tasks_transport_http

import (
	"net/http"

	core_context "github.com/GinciuuKitakaze/golang-todoapp/internal/core/context"
	core_errors "github.com/GinciuuKitakaze/golang-todoapp/internal/core/errors"
	core_logger "github.com/GinciuuKitakaze/golang-todoapp/internal/core/logger"
	core_http_request "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/request"
	core_http_response "github.com/GinciuuKitakaze/golang-todoapp/internal/core/transport/http/response"
)

// DeleteTask   godoc
// @Summary     Удаление задачи
// @Description Удалить существующую в системе задачу по её ID
// @Tags        tasks
// @Param       id path int true "ID удаляемой задачи"
// @Success     204     "Успешное удаление задачи"
// @Failure     400     {object} core_http_response.ErroResponse "Bad request"
// @Failure     404     {object} core_http_response.ErroResponse "Task not found"
// @Failure     500     {object} core_http_response.ErroResponse "Internal server error"
// @Router      /tasks/{id} [delete]
func (h *TasksHTTPHandler) DeleteTask(rw http.ResponseWriter, r *http.Request) {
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

	if err := h.taskService.DeleteTask(ctx, taskID, authorUserID); err != nil {
		responseHandler.ErrorResponse(
			err,
			"failed to delete task",
		)

		return
	}

	responseHandler.NoContentResponse()
}
