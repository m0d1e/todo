package database

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5/pgxpool"
	"todoapp/internal/domain"
)

type storage struct {
	pool *pgxpool.Pool
}

func NewDataBase(connURL string) (domain.TodoRepository, error) {
	pool, err := pgxpool.New(context.Background(), connURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	
	_, err = pool.Exec(context.Background(),
		`create table if not exists TODOs (
  			id serial primary key,
  			description text not null unique,
  			done boolean not null default false,
  			createdAt timestamp with time zone default current_timestamp
		)`)
	if err != nil {
		return nil, fmt.Errorf("failed to create table error: %w", err)
	}
	
	return &storage{pool: pool}, err
}
