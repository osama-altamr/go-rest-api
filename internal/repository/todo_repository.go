package repository

import (
	"context"
	"fmt"
	"time"
	"todo_api/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateTodo(pool *pgxpool.Pool, title string, completed bool, userId string) (*models.Todo, error) {
	var ctx context.Context
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var query string = `
	INSERT INTO todos (title, completed, user_id)
	VALUES($1, $2, $3)
	RETURNING id, title, completed, created_at, updated_at
	`
	var todo models.Todo

	var err error = pool.QueryRow(ctx, query, title, completed, userId).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Completed,
		&todo.CreatedAt,
		&todo.UpdatedAt,
		&todo.UserId,
	)

	if err != nil {
		return nil, err
	}

	return &todo, nil
}

func GetAllTodos(pool *pgxpool.Pool, userId string) ([]models.Todo, error) {
	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var query string = `
	SELECT id, title, completed, created_at, updated_at, user_id
	FROM todos
	WHERE user_id = $1
	ORDER BY created_at DESC
	`
	var rows, err = pool.Query(ctx, query, userId)

	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var todos []models.Todo = []models.Todo{}

	for rows.Next() {
		var todo models.Todo

		err = rows.Scan(
			&todo.ID,
			&todo.Title,
			&todo.Completed,
			&todo.CreatedAt,
			&todo.UpdatedAt,
			&todo.UserId,
		)
		if err != nil {
			return nil, err
		}

		todos = append(todos, todo)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}

	return todos, nil
}

func GetTodoByID(pool *pgxpool.Pool, id int, userId string) (*models.Todo, error) {
	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var query string = `
	SELECT id, title, completed, created_at, updated_at, user_id
	FROM todos
	WHERE id = $1 AND user_id = $2
	`

	var todo models.Todo
	var err error = pool.QueryRow(ctx, query, id, userId).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Completed,
		&todo.CreatedAt,
		&todo.UpdatedAt,
		&todo.UserId,
	)

	if err != nil {
		return nil, err
	}
	return &todo, nil
}

func UpdateTodo(pool *pgxpool.Pool, id int, title string, completed bool, userId string) (*models.Todo, error) {
	var ctx context.Context
	var cancel context.CancelFunc
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var query string = `
	UPDATE todos 
	SET title = $1, completed = $2, updated_at=CURRENT_TIMESTAMP
	WHERE id = $3 AND user_id = $4
	RETURNING id, title, completed, created_at, updated_at
	`
	var todo models.Todo

	var err error = pool.QueryRow(ctx, query, title, completed, id, userId).Scan(
		&todo.ID,
		&todo.Title,
		&todo.Completed,
		&todo.CreatedAt,
		&todo.UpdatedAt,
		&todo.UserId,
	)

	if err != nil {
		return nil, err
	}

	return &todo, nil
}

func DeleteTodoByID(pool *pgxpool.Pool, id int, userId string) error {
	var ctx context.Context
	var cancel context.CancelFunc

	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var query string = `
	DELETE
	FROM todos
	WHERE id = $1 AND user_id = $2
	`
	var commandTag, err = pool.Exec(ctx, query, id, userId)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return fmt.Errorf("not_found")
	}
	return nil
}
