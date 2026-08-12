package taksk_service

import (
	"context"
	"fmt"

	"github.com/GinciuuKitakaze/golang-todoapp/internal/core/domain"
)

func (s *TasksService) GetTask(
	ctx context.Context,
	id int,
	userID int,
) (domain.Task, error) {
	task, err := s.tasksRepository.GetTask(ctx, id, userID)
	if err != nil {
		return domain.Task{}, fmt.Errorf(
			"get task from repository: %w",
			err,
		)
	}

	return task, nil
}
