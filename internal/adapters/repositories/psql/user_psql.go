package psql

import (
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/infrastructure/db/dbmodel"
)

type UserRepository struct {
	q *dbmodel.Queries
}

func ProvideUserRepository(q *dbmodel.Queries) *UserRepository {
	return &UserRepository{
		q: q,
	}
}