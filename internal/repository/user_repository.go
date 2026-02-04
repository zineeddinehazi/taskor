package repository

import (
	"context"
	"example/taskor/internal/models"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateUser(pool *pgxpool.Pool, email string, password string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	query := `
		INSERT INTO users (email, password)
		VALUES ($1, $2)
		RETURNING id, email, created_at, updated_at;
	`
	var createdUser models.User
	err := pool.QueryRow(ctx, query, email, password).Scan(
		&createdUser.ID,
		&createdUser.Email,
		&createdUser.CreatedAt,
		&createdUser.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &createdUser, nil
}

func GetAllUsers(pool *pgxpool.Pool) (*[]models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// Exclude password column.
	querry := `
		SELECT id, email, created_at, updated_at FROM users
		ORDER BY created_at;
	`
	rows, err := pool.Query(ctx, querry)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var allUsers []models.User
	for rows.Next() {
		var user models.User
		// Skip password
		err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.CreatedAt,
			&user.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		allUsers = append(allUsers, user)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return &allUsers, nil
}

func GetUserByEmail(pool *pgxpool.Pool, email string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	query := `
		SELECT id, email, password, created_at, updated_at FROM users
		WHERE email = $1;
	`
	var gotUser models.User
	err := pool.QueryRow(ctx, query, email).Scan(
		&gotUser.ID,
		&gotUser.Email,
		&gotUser.Password,
		&gotUser.CreatedAt,
		&gotUser.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &gotUser, nil
}

func GetUserByID(pool *pgxpool.Pool, id string) (*models.User, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	query := `
		SELECT id, email, created_at, updated_at FROM users
		WHERE id = $1;
	`
	var gotUser models.User
	err := pool.QueryRow(ctx, query, id).Scan(
		&gotUser.ID,
		&gotUser.Email,
		&gotUser.CreatedAt,
		&gotUser.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &gotUser, nil
}
