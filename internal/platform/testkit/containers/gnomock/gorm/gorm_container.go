package gorm

import (
	"context"
	"log"
	"testing"

	"emperror.dev/errors"
	gormPostgres "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/testkit/containers/contracts"
	"github.com/orlangure/gnomock"
	"github.com/orlangure/gnomock/preset/postgres"
	"gorm.io/gorm"
)

const gnomockTestCredential = "genomocktest"

type gnoMockGormContainer struct {
	container      *gnomock.Container
	defaultOptions *contracts.PostgresContainerOptions
}

func NewGnoMockGormContainer() contracts.GormContainer {
	return &gnoMockGormContainer{
		defaultOptions: &contracts.PostgresContainerOptions{
			Database:  "test_db",
			Port:      "5432",
			Host:      "localhost",
			UserName:  gnomockTestCredential,
			Password:  gnomockTestCredential,
			Tag:       "latest",
			ImageName: "postgres",
			Name:      "postgresql-genomock-container",
		},
	}
}

func (g *gnoMockGormContainer) PopulateContainerOptions(
	ctx context.Context,
	t *testing.T,
	options ...*contracts.PostgresContainerOptions,
) (*gormPostgres.GormOptions, error) {
	// https://github.com/orlangure/gnomock
	gnomock.WithContext(ctx)

	runOption := g.getRunOptions(options...)

	container, err := gnomock.Start(runOption)
	if container == nil || err != nil {
		log.Fatal(errors.New("error creating postgres container"))

		return nil, err
	}

	g.container = container
	g.defaultOptions.HostPort = container.DefaultPort()

	t.Cleanup(func() {
		if err := gnomock.Stop(container); err != nil {
			t.Logf("failed to stop gnomock postgres container: %v", err)
		}
	})

	gormContainerOptions := &gormPostgres.GormOptions{
		Port:     g.defaultOptions.HostPort,
		Host:     container.Host,
		Password: g.defaultOptions.Password,
		DBName:   g.defaultOptions.Database,
		SSLMode:  false,
		User:     g.defaultOptions.UserName,
	}

	return gormContainerOptions, nil
}

func (g *gnoMockGormContainer) Start(
	ctx context.Context,
	t *testing.T,
	options ...*contracts.PostgresContainerOptions,
) (*gorm.DB, error) {
	gormOptions, err := g.PopulateContainerOptions(ctx, t, options...)
	if err != nil {
		return nil, err
	}

	db, err := gormPostgres.NewGorm(gormOptions)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func (g *gnoMockGormContainer) Cleanup(_ context.Context) error {
	return gnomock.Stop(g.container)
}

func (g *gnoMockGormContainer) getRunOptions(
	opts ...*contracts.PostgresContainerOptions,
) gnomock.Preset {
	if len(opts) > 0 && opts[0] != nil {
		g.applyOptionOverrides(opts[0])
	}

	p := postgres.Preset(
		postgres.WithDatabase(g.defaultOptions.Database),
		postgres.WithUser(g.defaultOptions.UserName, g.defaultOptions.Password),
		postgres.WithVersion(g.defaultOptions.Tag),
	)

	return p
}

func (g *gnoMockGormContainer) applyOptionOverrides(option *contracts.PostgresContainerOptions) {
	if option.ImageName != "" {
		g.defaultOptions.ImageName = option.ImageName
	}

	if option.Host != "" {
		g.defaultOptions.Host = option.Host
	}

	if option.Port != "" {
		g.defaultOptions.Port = option.Port
	}

	if option.UserName != "" {
		g.defaultOptions.UserName = option.UserName
	}

	if option.Password != "" {
		g.defaultOptions.Password = option.Password
	}

	if option.Tag != "" {
		g.defaultOptions.Tag = option.Tag
	}
}
