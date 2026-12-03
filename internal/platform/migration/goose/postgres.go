package goose

// https://github.com/pressly/goose#embedded-sql-migrations

import (
	"context"
	"database/sql"
	"errors"
	"strconv"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	migration "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/migration"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/migration/contracts"
	"github.com/pressly/goose/v3"
)

type goosePostgresMigrator struct {
	config *migration.Options
	db     *sql.DB
	logger logger.Logger
}

func NewGoosePostgres(
	config *migration.Options,
	db *sql.DB,
	log logger.Logger,
) contracts.PostgresMigrationRunner {
	goose.SetBaseFS(nil)

	return &goosePostgresMigrator{config: config, db: db, logger: log}
}

func (m *goosePostgresMigrator) Up(ctx context.Context, version uint) error {
	err := m.executeCommand(ctx, migration.Up, version)

	return err
}

func (m *goosePostgresMigrator) Down(ctx context.Context, version uint) error {
	err := m.executeCommand(ctx, migration.Down, version)

	return err
}

var errInvalidMigrationDirection = errors.New("invalid migration direction")

func (m *goosePostgresMigrator) executeCommand(
	ctx context.Context,
	command migration.CommandType,
	version uint,
) error {
	switch command {
	case migration.Up:
		if version == 0 {
			// In test environment, we need a fix for applying application working directory correctly. we will apply this in our environment setup process in `config/environment` file
			return goose.RunContext(ctx, "up", m.db, m.config.MigrationsDir)
		}

		return goose.RunContext(
			ctx,
			"up-to VERSION ",
			m.db,
			m.config.MigrationsDir,
			strconv.FormatUint(uint64(version), 10),
		)
	case migration.Down:
		if version == 0 {
			return goose.RunContext(ctx, "down", m.db, m.config.MigrationsDir)
		}

		return goose.RunContext(
			ctx,
			"down-to VERSION ",
			m.db,
			m.config.MigrationsDir,
			strconv.FormatUint(uint64(version), 10),
		)
	default:
		return errInvalidMigrationDirection
	}
}
