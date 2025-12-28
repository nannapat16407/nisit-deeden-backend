//go:build wireinject
// +build wireinject

package wire

import (
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/adapters/rest"
	"github.com/google/wire"
)

func InitializeHandler() *rest.Handler {
	wire.Build(
		ConfigSet,
		InfraSet,
		ProvideContext,
		RepositorySet,
		ServiceSet,
		HandlerSet,
	)
	return &rest.Handler{}
}
