package tasks_postgres_repository

import (
	"context"
	"fmt"

	core_errors "github.com/GinciuuKitakaze/golang-todoapp/internal/core/errors"
)

func (r *TasksRepository) DeleteTask(
	ctx context.Context,
	id int,
	userID int,
) error {
	ctx, cancel := context.WithTimeout(ctx, r.pool.OpTimeout())
	defer cancel()

	query := `
	DELETE FROM todoapp.tasks
	WHERE id=$1 AND author_user_id=$2;
	`

	cmdTag, err := r.pool.Exec(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("exec query: %w", err)
	}

	if cmdTag.RowsAffected() == 0 {
		return fmt.Errorf(
			"task with id='%d': %w",
			id,
			core_errors.ErrNotFound,
		)
	}

	return nil
}
