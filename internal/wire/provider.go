package wire

import (
	"github.com/google/wire"

	"github.com/nannapat16407/nisit-deeden-backend/configs"
	"github.com/nannapat16407/nisit-deeden-backend/domain/repositories"
	"github.com/nannapat16407/nisit-deeden-backend/domain/usecases"
	"github.com/nannapat16407/nisit-deeden-backend/internal/adapters/repositories/psql"
	"github.com/nannapat16407/nisit-deeden-backend/internal/adapters/rest"
	"github.com/nannapat16407/nisit-deeden-backend/internal/infrastructure/db"
	"github.com/nannapat16407/nisit-deeden-backend/internal/infrastructure/s3"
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
    psql.ProvideRoleRepository,
    psql.ProvideAnnouncementRepository,
    psql.ProvideUniversityRepository,
    psql.ProvidePeriodRepository,
    psql.ProvideCampusRepository,
    psql.ProvideFacultyRepository,
    wire.Bind(new(repositories.UserRepository), new(*psql.UserRepository)),
    wire.Bind(new(repositories.DepartmentRepository), new(*psql.DepartmentRepository)),
    wire.Bind(new(repositories.DepartmentHeadRepository), new(*psql.DepartmentHeadRepository)),
    wire.Bind(new(repositories.RequestRepository), new(*psql.RequestRepository)),
    wire.Bind(new(repositories.RoleRepository), new(*psql.RoleRepository)),
    wire.Bind(new(repositories.AnnouncementRepository), new(*psql.AnnouncementRepository)),
    wire.Bind(new(repositories.StudentRepository), new(*psql.StudentRepository)),
    wire.Bind(new(repositories.SDRepository), new(*psql.SDRepository)),
    wire.Bind(new(repositories.UniversityRepository), new(*psql.UniversityRepository)),
    wire.Bind(new(repositories.PeriodRepository), new(*psql.PeriodRepository)),
    wire.Bind(new(repositories.CampusRepository), new(*psql.CampusRepository)),
    wire.Bind(new(repositories.FacultyRepository), new(*psql.FacultyRepository)),
)

var ServiceSet = wire.NewSet(
    usecases.ProvideUserUseCase,
    usecases.ProvideAuthUseCase,
    usecases.ProvideSDUseCase,
    usecases.ProvideStudentUseCase,
    usecases.ProvideDepartmentHeadUseCase,
    usecases.ProvideRequestUseCase,
    usecases.ProvideUniversityUseCase,
    usecases.ProvideCommitteeUseCase,
    usecases.ProvidePresidentUseCase,
    usecases.ProvideUploadUseCase,
    usecases.ProvideAdminUseCase,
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
    rest.ProvideUniversityHandler,
    rest.ProvideCommitteeHandler,
    rest.ProvidePresidentHandler,
    rest.ProvideUploadHandler,
    rest.ProvideAdminHandler,
)