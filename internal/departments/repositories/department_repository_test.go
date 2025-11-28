package repositories

import (
	"context"
	"regexp"
	"testing"
	"time"

	"abcen-api/database"
	"abcen-api/hooks"
	"abcen-api/internal/departments/models/dao"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func NewMockDB() (*gorm.DB, sqlmock.Sqlmock, error) {
	db, mock, err := sqlmock.New()
	if err != nil {
		return nil, nil, err
	}

	gormDB, err := gorm.Open(postgres.New(postgres.Config{
		Conn: db,
	}), &gorm.Config{})
	if err != nil {
		return nil, nil, err
	}

	return gormDB, mock, nil
}

func TestDepartmentRepository_CreateDepartment(t *testing.T) {
	gormDB, mock, err := NewMockDB()
	assert.NoError(t, err)
	defer func() {
		_ = mock.ExpectationsWereMet()
	}()

	dbWrapper := database.NewDBWrapper(gormDB, hooks.NewHookManager())
	repo := NewDepartmentRepository(dbWrapper)

	department := &dao.Department{
		CorporateID: 1,
		Name:        "Test Department",
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "departments" ("corporate_id","name","created_at","updated_at","deleted_at") VALUES ($1,$2,$3,$4,$5) RETURNING "id"`)).
		WithArgs(department.CorporateID, department.Name, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	mock.ExpectCommit()

	err = repo.CreateDepartment(context.Background(), department)
	assert.NoError(t, err)
	assert.NotZero(t, department.ID)
}

func TestDepartmentRepository_GetDepartmentByID(t *testing.T) {
	gormDB, mock, err := NewMockDB()
	assert.NoError(t, err)
	defer func() {
		_ = mock.ExpectationsWereMet()
	}()

	dbWrapper := database.NewDBWrapper(gormDB, hooks.NewHookManager())
	repo := NewDepartmentRepository(dbWrapper)

	expectedDepartment := &dao.Department{
		ID:          1,
		CorporateID: 1,
		Name:        "Test Department",
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	rows := sqlmock.NewRows([]string{"id", "corporate_id", "name", "created_at", "updated_at"}).
		AddRow(expectedDepartment.ID, expectedDepartment.CorporateID, expectedDepartment.Name, expectedDepartment.CreatedAt, expectedDepartment.UpdatedAt)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "departments" WHERE "departments"."id" = $1 AND "departments"."deleted_at" IS NULL ORDER BY "departments"."id" LIMIT $2`)).
		WithArgs(1, 1).
		WillReturnRows(rows)

	department, err := repo.GetDepartmentByID(context.Background(), 1)
	assert.NoError(t, err)
	assert.NotNil(t, department)
	assert.Equal(t, expectedDepartment.Name, department.Name)
}

func TestDepartmentRepository_GetAllDepartments(t *testing.T) {
	gormDB, mock, err := NewMockDB()
	assert.NoError(t, err)
	defer func() {
		_ = mock.ExpectationsWereMet()
	}()

	dbWrapper := database.NewDBWrapper(gormDB, hooks.NewHookManager())
	repo := NewDepartmentRepository(dbWrapper)

	expectedDepartments := []dao.Department{
		{ID: 1, CorporateID: 1, Name: "Department 1", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: 2, CorporateID: 1, Name: "Department 2", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	rows := sqlmock.NewRows([]string{"id", "corporate_id", "name", "created_at", "updated_at"}).
		AddRow(expectedDepartments[0].ID, expectedDepartments[0].CorporateID, expectedDepartments[0].Name, expectedDepartments[0].CreatedAt, expectedDepartments[0].UpdatedAt).
		AddRow(expectedDepartments[1].ID, expectedDepartments[1].CorporateID, expectedDepartments[1].Name, expectedDepartments[1].CreatedAt, expectedDepartments[1].UpdatedAt)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "departments" WHERE "departments"."deleted_at" IS NULL`)).
		WillReturnRows(rows)

	departments, err := repo.GetAllDepartments(context.Background())
	assert.NoError(t, err)
	assert.NotNil(t, departments)
	assert.Len(t, departments, 2)
	assert.Equal(t, expectedDepartments[0].Name, departments[0].Name)
}

func TestDepartmentRepository_UpdateDepartment(t *testing.T) {
	gormDB, mock, err := NewMockDB()
	assert.NoError(t, err)
	defer func() {
		_ = mock.ExpectationsWereMet()
	}()

	dbWrapper := database.NewDBWrapper(gormDB, hooks.NewHookManager())
	repo := NewDepartmentRepository(dbWrapper)

	department := &dao.Department{
		ID:          1,
		CorporateID: 1,
		Name:        "Updated Department",
	}

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "departments" SET "corporate_id"=$1,"name"=$2,"created_at"=$3,"updated_at"=$4,"deleted_at"=$5 WHERE "departments"."deleted_at" IS NULL AND "id" = $6`)).
		WithArgs(department.CorporateID, department.Name, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), department.ID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = repo.UpdateDepartment(context.Background(), department)
	assert.NoError(t, err)
}

func TestDepartmentRepository_DeleteDepartment(t *testing.T) {
	gormDB, mock, err := NewMockDB()
	assert.NoError(t, err)
	defer func() {
		_ = mock.ExpectationsWereMet()
	}()

	dbWrapper := database.NewDBWrapper(gormDB, hooks.NewHookManager())
	repo := NewDepartmentRepository(dbWrapper)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "departments" SET "deleted_at"=$1 WHERE "departments"."id" = $2 AND "departments"."deleted_at" IS NULL`)).
		WithArgs(sqlmock.AnyArg(), 1).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = repo.DeleteDepartment(context.Background(), 1)
	assert.NoError(t, err)
}

func TestDepartmentRepository_GetDepartmentsByCorporateID(t *testing.T) {
	gormDB, mock, err := NewMockDB()
	assert.NoError(t, err)
	defer func() {
		_ = mock.ExpectationsWereMet()
	}()

	dbWrapper := database.NewDBWrapper(gormDB, hooks.NewHookManager())
	repo := NewDepartmentRepository(dbWrapper)

	expectedDepartments := []dao.Department{
		{ID: 1, CorporateID: 1, Name: "Department 1", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: 2, CorporateID: 1, Name: "Department 2", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	rows := sqlmock.NewRows([]string{"id", "corporate_id", "name", "created_at", "updated_at"}).
		AddRow(expectedDepartments[0].ID, expectedDepartments[0].CorporateID, expectedDepartments[0].Name, expectedDepartments[0].CreatedAt, expectedDepartments[0].UpdatedAt).
		AddRow(expectedDepartments[1].ID, expectedDepartments[1].CorporateID, expectedDepartments[1].Name, expectedDepartments[1].CreatedAt, expectedDepartments[1].UpdatedAt)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "departments" WHERE corporate_id = $1 AND "departments"."deleted_at" IS NULL`)).
		WithArgs(1).
		WillReturnRows(rows)

	departments, err := repo.GetDepartmentsByCorporateID(context.Background(), 1)
	assert.NoError(t, err)
	assert.NotNil(t, departments)
	assert.Len(t, departments, 2)
	assert.Equal(t, expectedDepartments[0].Name, departments[0].Name)
}
