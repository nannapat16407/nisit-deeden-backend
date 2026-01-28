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
    psql.ProvideSDRepository,
    wire.Bind(new(repositories.UserRepository), new(*psql.UserRepository)),
    wire.Bind(new(repositories.SDRepository), new(*psql.SDRepository)),
)

var ServiceSet = wire.NewSet(
    usecases.ProvideUserUseCase,
    usecases.ProvideAuthUseCase,
    usecases.ProvideSDUseCase,
)

var HandlerSet = wire.NewSet(
    rest.ProvideUserHandler,
    rest.ProvideAuthHandler,
    rest.ProvideSDHandler,
    rest.ProvideHandler,
)