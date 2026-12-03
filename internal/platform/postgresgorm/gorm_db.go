package postgresgorm

import (
	"context"
	"database/sql"
	"fmt"

	"emperror.dev/errors"
	"github.com/glebarez/sqlite"
	defaultlogger "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/defaultlogger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/external/gromlog"
	gormPostgres "gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/plugin/opentelemetry/tracing"
)

func NewGorm(cfg *GormOptions) (*gorm.DB, error) {
	if cfg.DBName == "" {
		return nil, errors.New("dbName is required in the config")
	}

	if cfg.UseSQLLite {
		db, err := createSQLLiteDB(cfg.DNS())

		return db, err
	}

	// InMemory doesn't work correctly with transactions - seems when we `Begin` a transaction on gorm.DB (with SQLLite in-memory) our previous gormDB before transaction will remove and the new gormDB with tx will go on the memory
	if cfg.UseInMemory {
		db, err := createInMemoryDB()

		return db, err
	}

	err := createPostgresDB(cfg)
	if err != nil {
		return nil, err
	}

	dataSourceName := fmt.Sprintf(
		"host=%s port=%d user=%s dbname=%s password=%s",
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.DBName,
		cfg.Password,
	)

	gormDb, err := gorm.Open(
		gormPostgres.Open(dataSourceName),
		&gorm.Config{
			Logger: gromlog.NewGormCustomLogger(defaultlogger.GetLogger()),
		},
	)
	if err != nil {
		return nil, err
	}

	// add tracing to gorm
	if cfg.EnableTracing {
		if err = gormDb.Use(tracing.NewPlugin()); err != nil {
			defaultlogger.GetLogger().Errorf("failed to enable gorm tracing: %+v", err)
		}
	}

	return gormDb, nil
}

func createInMemoryDB() (*gorm.DB, error) {
	// https://gorm.io/docs/connecting_to_the_database.html#SQLite
	// https://github.com/glebarez/sqlite
	// https://www.connectionstrings.com/sqlite/
	db, err := gorm.Open(
		sqlite.Open(":memory:"),
		&gorm.Config{
			Logger: gromlog.NewGormCustomLogger(defaultlogger.GetLogger()),
		})

	return db, err
}

func createSQLLiteDB(dbFilePath string) (*gorm.DB, error) {
	// https://gorm.io/docs/connecting_to_the_database.html#SQLite
	// https://github.com/glebarez/sqlite
	// https://www.connectionstrings.com/sqlite/
	gormSQLLiteDB, err := gorm.Open(
		sqlite.Open(dbFilePath),
		&gorm.Config{
			Logger: gromlog.NewGormCustomLogger(defaultlogger.GetLogger()),
		})

	return gormSQLLiteDB, err
}

func NewSQLDB(orm *gorm.DB) (*sql.DB, error) {
	return orm.DB()
}

func createPostgresDB(cfg *GormOptions) error {
	var db *sql.DB

	// we should choose a default database in the connection, but because we don't have a database yet we specify postgres default database 'postgres'
	dataSourceName := fmt.Sprintf(
		"host=%s port=%d user=%s dbname=%s password=%s",
		cfg.Host,
		cfg.Port,
		cfg.User,
		"postgres",
		cfg.Password,
	)

	postgresGormDB, err := gorm.Open(
		gormPostgres.Open(dataSourceName),
		&gorm.Config{
			Logger: gromlog.NewGormCustomLogger(defaultlogger.GetLogger()),
		},
	)
	if err != nil {
		return err
	}

	db, err = postgresGormDB.DB()
	if err != nil {
		return err
	}

	rows, err := db.QueryContext(
		context.Background(),
		fmt.Sprintf(
			"SELECT 1 FROM  pg_catalog.pg_database WHERE datname='%s'",
			cfg.DBName,
		),
	)
	if err != nil {
		return err
	}

	defer rows.Close()

	var exists int
	if rows.Next() {
		err = rows.Scan(&exists)
		if err != nil {
			return err
		}
	}

	if err := rows.Err(); err != nil {
		return err
	}

	if exists == 1 {
		return nil
	}

	_, err = db.ExecContext(context.Background(), fmt.Sprintf("CREATE DATABASE %s", cfg.DBName))
	if err != nil {
		return err
	}

	defer db.Close()

	return nil
}
