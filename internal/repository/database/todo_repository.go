package database

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"todoapp/internal/domain"
)

func (s *storage) Save(todo domain.Todo) (domain.Todo, error) {
	const sqlQuery string = `
		insert into TODOs (description, done) values ($1, $2)
		returning id, description, done, createdat;`
	var created domain.Todo
	
	err := s.pool.QueryRow(context.Background(), sqlQuery, todo.Description, todo.Done).
		Scan(&created.ID, &created.Description, &created.Done, &created.CreatedAt)
	
	var pgErr *pgconn.PgError
	if err != nil {
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return created, fmt.Errorf("todo with this description already exists")
		}
		return created, fmt.Errorf("failed to insert todo: %w", err)
	}
	
	return created, nil
}

func (s *storage) GetById(id int) (domain.Todo, error) {
	const sqlQuery = `
		select id, description, done, createdAt from TODOs where id = $1;`
	var todo domain.Todo
	
	err := s.pool.QueryRow(context.Background(), sqlQuery, id).Scan(&todo.ID, &todo.Description, &todo.Done, &todo.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Todo{}, fmt.Errorf("todo with ID %d not found", id)
		}
		return domain.Todo{}, fmt.Errorf("failed to get todo by ID %d: %w", id, err)
	}
	return todo, nil
}

func (s *storage) GetAll() ([]domain.Todo, error) {
	const sqlQuery = `
		select id, description, done, createdAt from TODOs;`
	var todos []domain.Todo
	
	rows, err := s.pool.Query(context.Background(), sqlQuery)
	if err != nil {
		return nil, fmt.Errorf("failed to get todos: %w", err)
	}
	defer rows.Close()
	
	for rows.Next() {
		var todo domain.Todo
		err := rows.Scan(
			&todo.ID,
			&todo.Description,
			&todo.Done,
			&todo.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan todo with ID %d: %w", todo.ID, err)
		}
		todos = append(todos, todo)
	}
	return todos, nil
}

func (s *storage) Update(id int, newTodo domain.Todo) (int, error) {
	const sqlQuery = `
		update TODOs
		set description = $1, done = $2
		where id = $3;`
	
	cmtg, err := s.pool.Exec(context.Background(), sqlQuery, newTodo.Description, newTodo.Done, id)
	if err != nil {
		return 0, fmt.Errorf("failed to update todo with ID %d: %w", id, err)
	}
	if cmtg.RowsAffected() == 0 {
		return 0, fmt.Errorf("todo with ID %d not found", id)
	}
	return id, nil
}

func (s *storage) DeleteById(id int) (int, error) {
	const sqlQuery = `
		delete from TODOs where id = $1;`
	
	cmtg, err := s.pool.Exec(context.Background(), sqlQuery, id)
	if err != nil {
		return 0, fmt.Errorf("failed to delete todo with ID %d: %w", id, err)
	}
	if cmtg.RowsAffected() == 0 {
		return 0, fmt.Errorf("todo with ID %d not found", id)
	}
	return id, nil
}
