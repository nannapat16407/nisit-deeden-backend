package rest

import "github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"

type UserHandler struct {
    userUseCase *usecases.UserUseCase
}

func ProvideUserHandler(userUseCase *usecases.UserUseCase) *UserHandler {
    return &UserHandler{ userUseCase: userUseCase }
}