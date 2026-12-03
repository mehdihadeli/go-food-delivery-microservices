package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"emperror.dev/errors"
	bun2 "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/bun"
	"github.com/uptrace/bun"
	"github.com/uptrace/bun/dialect/pgdialect"
	"github.com/uptrace/bun/driver/pgdriver"
)

var errDBNameRequired = errors.New("DBName is required in the config")

func NewBunDB(cfg *bun2.Config) (*bun.DB, error) {
	if cfg.DBName == "" {
		return nil, errDBNameRequired
	}

	err := createDB(cfg)
	if err != nil {
		return nil, err
	}

	// https://bun.uptrace.dev/postgres/#pgdriver
	datasource := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		cfg.DBName,
	)
	sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(datasource)))

	db := bun.NewDB(sqldb, pgdialect.New())

	return db, nil
}

func createDB(cfg *bun2.Config) error {
	ctx := context.Background()
	// we should choose a default database in the connection, but because we don't have a database yet we specify postgres default database 'postgres'
	datasource := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=disable",
		cfg.User,
		cfg.Password,
		cfg.Host,
		cfg.Port,
		"postgres",
	)

	sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(datasource)))

	var exists int

	rows, err := sqldb.QueryContext(
		ctx,
		fmt.Sprintf("SELECT 1 FROM  pg_catalog.pg_database WHERE datname='%s'", cfg.DBName),
	)
	if err != nil {
		return err
	}

	defer rows.Close()

	if rows.Next() {
		err = rows.Scan(&exists)
		if err != nil {
			return err
		}
	}

	err = rows.Err()
	if err != nil {
		return err
	}

	if exists == 1 {
		return nil
	}

	_, err = sqldb.ExecContext(ctx, fmt.Sprintf("CREATE DATABASE %s", cfg.DBName))
	if err != nil {
		return err
	}

	defer sqldb.Close()

	return nil
}
