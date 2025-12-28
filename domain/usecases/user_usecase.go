package usecases

import "github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/adapters/repositories/psql"

type UserUseCase struct {
	repo *psql.UserRepository
}

func ProvideUserUseCase(repo *psql.UserRepository) *UserUseCase {
	return &UserUseCase{
		repo: repo,
	}
}
