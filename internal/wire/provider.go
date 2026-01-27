package wire

import (
	"github.com/google/wire"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/configs"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/repositories"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/adapters/repositories/psql"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/adapters/rest"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/infrastructure/db"
)

var ConfigSet = wire.NewSet(
	configs.ProvideConfig,
)

var InfraSet = wire.NewSet(
	db.ProvideGormDB,
)

var RepositorySet = wire.NewSet(
	psql.ProvideUserRepository,
	psql.ProvideDepartmentRepository,
	wire.Bind(new(repositories.UserRepository), new(*psql.UserRepository)),
)

var ServiceSet = wire.NewSet(
	usecases.ProvideUserUseCase,
	usecases.ProvideAuthUseCase,
)

var HandlerSet = wire.NewSet(
	rest.ProvideUserHandler,
	rest.ProvideAuthHandler,
	rest.ProvideHandler,
)
