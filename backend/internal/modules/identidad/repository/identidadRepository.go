package repository

import "github.com/jackc/pgx/v5/pgxpool"

type IdentidadRepository struct {
	DB *pgxpool.Pool
}

func NewIdentidadRepository(db *pgxpool.Pool) *IdentidadRepository {
	return &IdentidadRepository{DB: db}
}
