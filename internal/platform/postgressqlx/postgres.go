package postgressqlx

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"time"

	"emperror.dev/errors"
	"github.com/Masterminds/squirrel"
	"github.com/doug-martin/goqu/v9"
	_ "github.com/jackc/pgx/v4/stdlib" // load pgx driver for PostgreSQL
	"github.com/jmoiron/sqlx"
	"github.com/uptrace/bun/driver/pgdriver"
)

type Sqlx struct {
	SqlxDB          *sqlx.DB
	DB              *sql.DB
	SquirrelBuilder squirrel.StatementBuilderType
	GoquBuilder     *goqu.SelectDataset
	config          *SqlxOptions
}

// NewSqlxConn creates a database connection with appropriate pool configuration
// and runs migration to prepare database.
//
// Migration will be omitted if appropriate config parameter set.
func NewSqlxConn(cfg *SqlxOptions) (*Sqlx, error) {
	// Define database connection settings.
	maxConn := envInt("DB_MAX_CONNECTIONS")
	maxIdleConn := envInt("DB_MAX_IDLE_CONNECTIONS")
	maxLifetimeConn := envInt("DB_MAX_LIFETIME_CONNECTIONS")

	var dataSourceName string

	if cfg.DBName == "" {
		return nil, errors.New("dbName is required in the config")
	}

	err := createDB(cfg)
	if err != nil {
		return nil, err
	}

	dataSourceName = fmt.Sprintf("host=%s port=%d user=%s dbname=%s password=%s",
		cfg.Host,
		cfg.Port,
		cfg.User,
		cfg.DBName,
		cfg.Password,
	)

	// Define database connection for PostgreSQL.
	db, err := sqlx.Connect("pgx", dataSourceName)
	if err != nil {
		return nil, fmt.Errorf("error, not connected to database, %w", err)
	}

	// stdlib package doesn't have a compat layer for pgxpool
	// so had to use standard sql api for pool configuration.
	db.SetMaxOpenConns(maxConn)
	db.SetMaxIdleConns(maxIdleConn)
	db.SetConnMaxLifetime(time.Duration(maxLifetimeConn)) // 0, connections are reused forever

	// Try to ping database.
	if err := db.PingContext(context.Background()); err != nil {
		defer db.Close() // close database connection

		return nil, fmt.Errorf("error, not sent ping to database, %w", err)
	}

	// squirrel
	squirrelBuilder := squirrel.StatementBuilder.
		PlaceholderFormat(squirrel.Dollar).RunWith(db)

	// goqu
	dialect := goqu.Dialect("postgres")
	database := dialect.DB(db)
	goquBuilder := database.From()

	sqlxClient := &Sqlx{
		DB:              db.DB,
		SqlxDB:          db,
		SquirrelBuilder: squirrelBuilder,
		GoquBuilder:     goquBuilder,
		config:          cfg,
	}

	return sqlxClient, nil
}

// envInt returns the integer value of an environment variable, or 0 when it is missing or invalid.
func envInt(key string) int {
	n, err := strconv.Atoi(os.Getenv(key))
	if err != nil {
		return 0
	}

	return n
}

func createDB(cfg *SqlxOptions) error {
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
		context.Background(),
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

	if err := rows.Err(); err != nil {
		return err
	}

	if exists == 1 {
		return nil
	}

	_, err = sqldb.ExecContext(context.Background(), fmt.Sprintf("CREATE DATABASE %s", cfg.DBName))
	if err != nil {
		return err
	}

	defer sqldb.Close()

	return nil
}

func (db *Sqlx) Close() {
	_ = db.DB.Close()
	_ = db.SqlxDB.Close()
}

// Ref:https://dev.to/techschoolguru/a-clean-way-to-implement-database-transaction-in-golang-2ba

// ExecTx executes a transaction with provided function.
func (db *Sqlx) ExecTx(ctx context.Context, fn func(*Sqlx) error) error {
	tx, err := db.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return err
	}

	err = fn(db)
	if err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("tx err: %w, rb err: %w", err, rbErr)
		}

		return err
	}

	return tx.Commit()
}
