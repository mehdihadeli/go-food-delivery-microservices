package main

import (
	"context"
	"os"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/config/environment"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger"
	defaultLogger "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/defaultlogger"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/external/fxlog"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/logger/zap"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/migration"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/migration/contracts"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/migration/goose"
	gormPostgres "github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/postgresgorm"
	appconfig "github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/config"
	"github.com/spf13/cobra"
	"go.uber.org/fx"
)

const upCommandName = "up"

func newMigrationCommand(use, short string, commandType migration.CommandType) *cobra.Command {
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Run: func(cmd *cobra.Command, _ []string) {
			executeMigration(cmd, commandType)
		},
	}

	cmd.Flags().Uint("version", 0, "Migration version")

	return cmd
}

func main() {
	cmdUp := newMigrationCommand(upCommandName, "Run an up migration", migration.Up)
	cmdDown := newMigrationCommand("down", "Run a down migration", migration.Down)

	rootCmd := &cobra.Command{
		Use:   "migration",
		Short: "A tool for running migrations",
		Run: func(cmd *cobra.Command, args []string) {
			// Execute the "up" subcommand when no subcommand is specified
			if len(args) == 0 {
				cmd.SetArgs([]string{upCommandName})

				if err := cmd.Execute(); err != nil {
					defaultLogger.GetLogger().Error(err)
					os.Exit(1)
				}
			}
		},
	}

	rootCmd.AddCommand(cmdUp)
	rootCmd.AddCommand(cmdDown)

	if err := rootCmd.Execute(); err != nil {
		defaultLogger.GetLogger().Error(err)
		os.Exit(1)
	}
}

func executeMigration(cmd *cobra.Command, commandType migration.CommandType) {
	version, err := cmd.Flags().GetUint("version")
	if err != nil {
		defaultLogger.GetLogger().Fatal(err)
	}

	app := fx.New(
		config.ModuleFunc(environment.Development),
		zap.Module(),
		fxlog.FxLogger(),
		gormPostgres.Module(),
		appconfig.Module(),
		// use go-migrate library for migration
		// gomigrate.Module,
		// use go-migrate library for migration
		goose.Module(),
		fx.Invoke(
			func(migrationRunner contracts.PostgresMigrationRunner, logger logger.Logger) {
				logger.Info("Migration process started...")

				switch commandType {
				case migration.Up:
					err = migrationRunner.Up(context.Background(), version)
				case migration.Down:
					err = migrationRunner.Down(context.Background(), version)
				}

				if err != nil {
					logger.Fatalf("migration failed, err: %s", err)
				}

				logger.Info("Migration completed...")
			},
		),
	)

	err = app.Start(context.Background())
	if err != nil {
		defaultLogger.GetLogger().Fatal(err)
	}

	err = app.Stop(context.Background())
	if err != nil {
		defaultLogger.GetLogger().Fatal(err)
	}
}
