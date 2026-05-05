//go:build wireinject
// +build wireinject

package wire

import (
	"github.com/nannapat16407/nisit-deeden-backend/internal/adapters/rest"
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