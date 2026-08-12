package taksk_service

import (
	"context"
	"fmt"
)

func (s *TasksService) DeleteTask(
	ctx context.Context,
	id int,
	userID int,
) error {
	if err := s.tasksRepository.DeleteTask(ctx, id, userID); err != nil {
		return fmt.Errorf(
			"delete task from repository: %w",
			err,
		)
	}

	return nil
}
