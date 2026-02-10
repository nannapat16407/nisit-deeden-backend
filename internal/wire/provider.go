package wire

import (
	"github.com/google/wire"

	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/configs"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/repositories"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/domain/usecases"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/adapters/repositories/psql"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/adapters/rest"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/infrastructure/db"
	"github.com/472-68-AgileDevOps/p2-final-project-backend-doggo/internal/infrastructure/s3"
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
    psql.ProvideStudentRepository,
    psql.ProvideDepartmentHeadRepository,
    psql.ProvideRequestRepository,
    wire.Bind(new(repositories.UserRepository), new(*psql.UserRepository)),
    wire.Bind(new(repositories.DepartmentHeadRepository), new(*psql.DepartmentHeadRepository)),
    wire.Bind(new(repositories.RequestRepository), new(*psql.RequestRepository)),
    wire.Bind(new(repositories.SDRepository), new(*psql.SDRepository)),
    wire.Bind(new(repositories.StudentRepository), new(*psql.StudentRepository)),
)

var ServiceSet = wire.NewSet(
    usecases.ProvideUserUseCase,
    usecases.ProvideAuthUseCase,
    usecases.ProvideSDUseCase,
    usecases.ProvideStudentUseCase,
    usecases.ProvideDepartmentHeadUseCase,
    usecases.ProvideRequestUseCase,
    s3.ProvideS3Service,
)

var HandlerSet = wire.NewSet(
    rest.ProvideUserHandler,
    rest.ProvideAuthHandler,
    rest.ProvideSDHandler,
    rest.ProvideStudentHandler,
    rest.ProvideHandler,
    rest.ProvideDepartmentHeadHandler,
    rest.ProvideRequestHandler,
)