package taksk_service

import (
	"context"

	"github.com/GinciuuKitakaze/golang-todoapp/internal/core/domain"
)

type TasksService struct {
	tasksRepository TaskRepository
}

type TaskRepository interface {
	CreateTask(
		ctx context.Context,
		taks domain.Task,
	) (domain.Task, error)

	GetTasks(
		ctx context.Context,
		userID int,
		limit *int,
		offset *int,
	) ([]domain.Task, error)

	GetTask(
		ctx context.Context,
		id int,
		userID int,
	) (domain.Task, error)

	DeleteTask(
		ctx context.Context,
		id int,
		userID int,
	) error

	PatchTask(
		ctx context.Context,
		id int,
		task domain.Task,
		userID int,
	) (domain.Task, error)
}

func NewTasksService(
	taskRepository TaskRepository,
) *TasksService {
	return &TasksService{
		tasksRepository: taskRepository,
	}
}
