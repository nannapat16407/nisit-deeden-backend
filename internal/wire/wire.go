//go:build wireinject
// +build wireinject

package wire

import (
	"github.com/BKN-CS-472-68-AgileDevOps/p2-final-project-backend-doggo/internal/adapters/rest"
	"github.com/google/wire"
)

func InitializeHandler() (*rest.Handler, error) { 
    wire.Build(
        ConfigSet,
        InfraSet,
        RepositorySet,
        ServiceSet,
        HandlerSet,
    )
    return &rest.Handler{}, nil 
}