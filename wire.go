//go:build wireinject

package main

import (
	"abcen-api/database"
	"abcen-api/hooks"
	"abcen-api/internal/imports/controllers"
	"abcen-api/internal/imports/repositories"
	"abcen-api/internal/imports/services"
	"abcen-api/logger"

	corporate_controllers "abcen-api/internal/corporates/controllers"
	corporate_repositories "abcen-api/internal/corporates/repositories"
	corporate_services "abcen-api/internal/corporates/services"

	department_controllers "abcen-api/internal/departments/controllers"
	department_repositories "abcen-api/internal/departments/repositories"
	department_services "abcen-api/internal/departments/services"

	"github.com/google/wire"
	"go.uber.org/zap"
)

var dbSet = wire.NewSet(
	database.NewPostgresDB,
	database.NewRedisDB,
	database.NewDBWrapper,
)

var loggerSet = wire.NewSet(
	logger.GetDefaultLogConfig,
	logger.NewLogger,
)

var hookSet = wire.NewSet(
	hooks.NewHookManager,
)

var repositorySet = wire.NewSet(
	repositories.NewImportLogRepository,
	wire.Bind(new(repositories.ImportLogRepositoryInterface), new(*repositories.ImportLogRepository)),
)

var serviceSet = wire.NewSet(
	services.NewImportLogService,
	wire.Bind(new(services.ImportLogServiceInterface), new(*services.ImportLogService)),
)

var controllerSet = wire.NewSet(
	controllers.NewImportLogController,
)

// Corporate Module Sets
var corporateRepositorySet = wire.NewSet(
	corporate_repositories.NewCorporateRepository,
	wire.Bind(new(corporate_repositories.CorporateRepositoryInterface), new(*corporate_repositories.CorporateRepository)),
)
var corporateServiceSet = wire.NewSet(
	corporate_services.NewCorporateService,
	wire.Bind(new(corporate_services.CorporateServiceInterface), new(*corporate_services.CorporateService)),
)
var corporateControllerSet = wire.NewSet(
	corporate_controllers.NewCorporateController,
)

// Department Module Sets
var departmentRepositorySet = wire.NewSet(
	department_repositories.NewDepartmentRepository,
	wire.Bind(new(department_repositories.DepartmentRepositoryInterface), new(*department_repositories.DepartmentRepository)),
)
var departmentServiceSet = wire.NewSet(
	department_services.NewDepartmentService,
	wire.Bind(new(department_services.DepartmentServiceInterface), new(*department_services.DepartmentService)),
)
var departmentControllerSet = wire.NewSet(
	department_controllers.NewDepartmentController,
)

type AppController struct {
	ImportLogController  *controllers.ImportLogController
	CorporateController  *corporate_controllers.CorporateController
	DepartmentController *department_controllers.DepartmentController
	HookManager          *hooks.HookManager
	Logger               *zap.Logger
}

func InitializeApp() (*AppController, error) {
	wire.Build(
		loggerSet,
		dbSet,
		hookSet,
		repositorySet,
		serviceSet,
		controllerSet,
		corporateRepositorySet,
		corporateServiceSet,
		corporateControllerSet,
		departmentRepositorySet,
		departmentServiceSet,
		departmentControllerSet,
		wire.Struct(new(AppController), "*"),
	)
	return &AppController{}, nil
}
