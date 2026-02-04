package repository

import (
	"context"
	"errors"
	"example/taskor/internal/models"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateTask(pool *pgxpool.Pool, title string, completed bool, userID string) (*models.Task, error) {
	// Setup a timeout so the database will not stay opened for long time.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	querry := `
		INSERT INTO tasks (title, completed, user_id)
		VALUES ($1, $2, $3)
		RETURNING id, title, completed, created_at, updated_at, user_id;
	`
	var createdTask models.Task
	err := pool.QueryRow(ctx, querry, title, completed, userID).Scan(
		&createdTask.ID,
		&createdTask.Title,
		&createdTask.Completed,
		&createdTask.CreatedAt,
		&createdTask.UpdatedAt,
		&createdTask.UserID,
	)
	if err != nil {
		return nil, err
	}
	return &createdTask, nil
}

func GetAllTasks(pool *pgxpool.Pool, userID string) (*[]models.Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	querry := `
		SELECT * FROM tasks
		WHERE user_id = $1
		ORDER BY created_at;
	`
	rows, err := pool.Query(ctx, querry, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var allTasks []models.Task
	// Iterate over rows
	for rows.Next() {
		var task models.Task
		err := rows.Scan(
			&task.ID,
			&task.Title,
			&task.Completed,
			&task.CreatedAt,
			&task.UpdatedAt,
			&task.UserID,
		)
		// Check error for each item.
		if err != nil {
			return nil, err
		}
		allTasks = append(allTasks, task)
	}
	// Check error for whole iteration.
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return &allTasks, nil
}

func GetTask(pool *pgxpool.Pool, id int, userID string) (*models.Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	querry := `
		SELECT * FROM tasks
		WHERE id = $1 AND user_id = $2;
	`
	var gotTask models.Task
	err := pool.QueryRow(ctx, querry, id, userID).Scan(
		&gotTask.ID,
		&gotTask.Title,
		&gotTask.Completed,
		&gotTask.CreatedAt,
		&gotTask.UpdatedAt,
		&gotTask.UserID,
	)
	if err != nil {
		return nil, err
	}
	return &gotTask, nil
}

func DeleteTask(pool *pgxpool.Pool, id int, userID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	querry := `
		DELETE FROM tasks
		WHERE id = $1 AND user_id = $2
		RETURNING id, title, completed, created_at, updated_at;
	`
	commandTag, err := pool.Exec(ctx, querry, id, userID)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return errors.New("Task not found")
	}
	return nil
}

func UpdateTask(pool *pgxpool.Pool, id int, title *string, completed *bool, userID string) (*models.Task, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// COALESCE to keep the previous value if new not provided.
	query := `
		UPDATE tasks
		SET title = COALESCE($1, title), completed = COALESCE($2, completed), updated_at = CURRENT_TIMESTAMP
		WHERE id = $3 AND user_id = $4
        RETURNING id, title, completed, created_at, updated_at, user_id;
	`
	var updatedTask models.Task
	err := pool.QueryRow(ctx, query, title, completed, id, userID).Scan(
		&updatedTask.ID,
		&updatedTask.Title,
		&updatedTask.Completed,
		&updatedTask.CreatedAt,
		&updatedTask.UpdatedAt,
		&updatedTask.UserID,
	)
	if err != nil {
		return nil, err
	}
	return &updatedTask, nil
}
