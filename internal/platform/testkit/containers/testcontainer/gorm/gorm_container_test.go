package gorm

import (
	"context"
	"testing"
	"time"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/core"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/external/fxlog"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/zap"
	gormPostgres "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm"
	"github.com/stretchr/testify/assert"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
	"gorm.io/gorm"
)

const postgresCredential = "postgres"

func Test_Custom_Gorm_Container(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	var gormDB *gorm.DB

	fxtest.New(t,
		config.ModuleFunc(environment.Test),
		zap.Module(),
		fxlog.FxLogger(),
		core.Module(),
		gormPostgres.Module(),
		fx.Decorate(ContainerOptionsDecorator(ctx, t)),
		fx.Populate(&gormDB),
	).RequireStart()

	assert.NotNil(t, gormDB)
}

func Test_Builtin_Postgres_Container(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// https://github.com/testcontainers/testcontainers-go/blob/f87445303764342cb09ae3cc0e1f80c082b003a4/modules/postgres/postgres_test.go
	ct, err := postgres.Run(
		ctx,
		postgresImage,
		postgres.WithDatabase(postgresCredential),
		postgres.WithUsername(postgresCredential),
		postgres.WithPassword(postgresCredential),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").
				WithOccurrence(2).
				WithStartupTimeout(5*time.Second),
		),
	)
	if err != nil {
		t.Fatal(err)
	}

	// Clean up the container after the test is complete
	t.Cleanup(func() {
		if err := ct.Terminate(ctx); err != nil {
			t.Fatalf("failed to terminate container: %s", err)
		}
	})

	host, err := ct.Host(ctx)
	if err != nil {
		t.Fatalf("failed to get container host: %s", err)
	}

	port, err := ct.MappedPort(ctx, "5432/tcp")
	if err != nil {
		t.Fatalf("failed to get mapped port: %s", err)
	}

	gormOptions := &gormPostgres.GormOptions{
		Port:     int(port.Num()),
		Host:     host,
		Password: postgresCredential,
		DBName:   postgresCredential,
		SSLMode:  false,
		User:     postgresCredential,
	}

	db, err := gormPostgres.NewGorm(gormOptions)
	if err != nil {
		t.Fatal(err)
	}

	assert.NotNil(t, db)
}
