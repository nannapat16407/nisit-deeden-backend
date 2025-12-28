package db

import (
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/infrastructure/db/dbmodel"
)

func ProvideQueries(pool *pgxpool.Pool) *dbmodel.Queries {
    return dbmodel.New(pool)
}