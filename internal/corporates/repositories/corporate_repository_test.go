package repositories

import (
	"context"
	"regexp"
	"testing"
	"time"

	"abcen-api/database"
	"abcen-api/hooks"
	"abcen-api/internal/corporates/models/dao"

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

func TestCorporateRepository_CreateCorporate(t *testing.T) {
	gormDB, mock, err := NewMockDB()
	assert.NoError(t, err)
	defer func() {
		_ = mock.ExpectationsWereMet()
	}()

	dbWrapper := database.NewDBWrapper(gormDB, hooks.NewHookManager())
	repo := NewCorporateRepository(dbWrapper)

	corporate := &dao.Corporate{
		Name: "Test Corporate",
	}

	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta(`INSERT INTO "corporates" ("name","created_at","updated_at","deleted_at") VALUES ($1,$2,$3,$4) RETURNING "id"`)).
		WithArgs(corporate.Name, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	mock.ExpectCommit()

	err = repo.CreateCorporate(context.Background(), corporate)
	assert.NoError(t, err)
	assert.NotZero(t, corporate.ID)
}

func TestCorporateRepository_GetCorporateByID(t *testing.T) {
	gormDB, mock, err := NewMockDB()
	assert.NoError(t, err)
	defer func() {
		_ = mock.ExpectationsWereMet()
	}()

	dbWrapper := database.NewDBWrapper(gormDB, hooks.NewHookManager())
	repo := NewCorporateRepository(dbWrapper)

	expectedCorporate := &dao.Corporate{
		ID:        1,
		Name:      "Test Corporate",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	rows := sqlmock.NewRows([]string{"id", "name", "created_at", "updated_at"}).
		AddRow(expectedCorporate.ID, expectedCorporate.Name, expectedCorporate.CreatedAt, expectedCorporate.UpdatedAt)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "corporates" WHERE "corporates"."id" = $1 AND "corporates"."deleted_at" IS NULL ORDER BY "corporates"."id" LIMIT $2`)).
		WithArgs(1, 1).
		WillReturnRows(rows)

	corporate, err := repo.GetCorporateByID(context.Background(), 1)
	assert.NoError(t, err)
	assert.NotNil(t, corporate)
	assert.Equal(t, expectedCorporate.Name, corporate.Name)
}

func TestCorporateRepository_GetAllCorporates(t *testing.T) {
	gormDB, mock, err := NewMockDB()
	assert.NoError(t, err)
	defer func() {
		_ = mock.ExpectationsWereMet()
	}()

	dbWrapper := database.NewDBWrapper(gormDB, hooks.NewHookManager())
	repo := NewCorporateRepository(dbWrapper)

	expectedCorporates := []dao.Corporate{
		{ID: 1, Name: "Corporate 1", CreatedAt: time.Now(), UpdatedAt: time.Now()},
		{ID: 2, Name: "Corporate 2", CreatedAt: time.Now(), UpdatedAt: time.Now()},
	}

	rows := sqlmock.NewRows([]string{"id", "name", "created_at", "updated_at"}).
		AddRow(expectedCorporates[0].ID, expectedCorporates[0].Name, expectedCorporates[0].CreatedAt, expectedCorporates[0].UpdatedAt).
		AddRow(expectedCorporates[1].ID, expectedCorporates[1].Name, expectedCorporates[1].CreatedAt, expectedCorporates[1].UpdatedAt)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "corporates" WHERE "corporates"."deleted_at" IS NULL`)).
		WillReturnRows(rows)

	corporates, err := repo.GetAllCorporates(context.Background())
	assert.NoError(t, err)
	assert.NotNil(t, corporates)
	assert.Len(t, corporates, 2)
	assert.Equal(t, expectedCorporates[0].Name, corporates[0].Name)
}

func TestCorporateRepository_UpdateCorporate(t *testing.T) {
	gormDB, mock, err := NewMockDB()
	assert.NoError(t, err)
	defer func() {
		_ = mock.ExpectationsWereMet()
	}()

	dbWrapper := database.NewDBWrapper(gormDB, hooks.NewHookManager())
	repo := NewCorporateRepository(dbWrapper)

	corporate := &dao.Corporate{
		ID:   1,
		Name: "Updated Corporate",
	}

	mock.ExpectBegin()
			mock.ExpectExec(regexp.QuoteMeta(`UPDATE "corporates" SET "name"=$1,"created_at"=$2,"updated_at"=$3,"deleted_at"=$4 WHERE "corporates"."deleted_at" IS NULL AND "id" = $5`)).
		WithArgs(corporate.Name, sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), corporate.ID).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = repo.UpdateCorporate(context.Background(), corporate)
	assert.NoError(t, err)
}

func TestCorporateRepository_DeleteCorporate(t *testing.T) {
	gormDB, mock, err := NewMockDB()
	assert.NoError(t, err)
	defer func() {
		_ = mock.ExpectationsWereMet()
	}()

	dbWrapper := database.NewDBWrapper(gormDB, hooks.NewHookManager())
	repo := NewCorporateRepository(dbWrapper)

	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta(`UPDATE "corporates" SET "deleted_at"=$1 WHERE "corporates"."id" = $2 AND "corporates"."deleted_at" IS NULL`)).
		WithArgs(sqlmock.AnyArg(), 1).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	err = repo.DeleteCorporate(context.Background(), 1)
	assert.NoError(t, err)
}
