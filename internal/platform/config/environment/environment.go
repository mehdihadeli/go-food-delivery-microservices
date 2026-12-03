package environment

import (
	"log"
	"os"
	"path/filepath"
	"syscall"

	"emperror.dev/errors"
	"github.com/joho/godotenv"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/constants"
	"github.com/spf13/viper"
)

type Environment string

const (
	Development = Environment(constants.Dev)
	Test        = Environment(constants.Test)
	Production  = Environment(constants.Production)
)

func ConfigAppEnv(environments ...Environment) Environment {
	environment := Environment("")
	if len(environments) > 0 {
		environment = environments[0]
	} else {
		environment = Development
	}

	// setup viper to read from os environment with `viper.Get`
	viper.AutomaticEnv()

	// Tests own their configuration. `environment.Test` always wins over an
	// ambient APP_ENV, so a developer's shell or `.env` file cannot redirect a
	// test run to the development configuration.
	if !environment.IsTest() {
		if manualEnv := os.Getenv(constants.AppEnv); manualEnv != "" {
			environment = Environment(manualEnv)
		}
	}

	// `.env` is a local development convenience, never a requirement. It is
	// only read when the application actually runs in development: tests and CI
	// build their configuration from config.test.json plus explicit process
	// environment variables, and a deployed app must never pick up a stray file.
	if environment.IsDevelopment() {
		// https://articles.wesionary.team/environment-variable-configuration-in-your-golang-project-using-viper-4e8289ef664d
		// load environment variables form .env files to system environment variables, it just finds `.env` file in our current `executing working directory` in our app for example `catalogs_service`
		err := loadEnvFilesRecursive()
		if err != nil {
			log.Printf(
				".env file not loaded, using config files and process env: %v",
				err,
			)
		}

		// an `.env` file may also select the environment name.
		if manualEnv := os.Getenv(constants.AppEnv); manualEnv != "" {
			environment = Environment(manualEnv)
		}
	}

	setRootWorkingDirectoryEnvironment()

	FixProjectRootWorkingDirectoryPath()

	return environment
}

func (env Environment) IsDevelopment() bool {
	return env == Development
}

func (env Environment) IsProduction() bool {
	return env == Production
}

func (env Environment) IsTest() bool {
	return env == Test
}

func (env Environment) GetEnvironmentName() string {
	return string(env)
}

func EnvString(key, fallback string) string {
	if value, ok := syscall.Getenv(key); ok {
		return value
	}

	return fallback
}

func loadEnvFilesRecursive() error {
	// Start from the current working directory
	dir, err := os.Getwd()
	if err != nil {
		return err
	}

	// Keep traversing up the directory hierarchy until you find an ".env" file
	for {
		envFilePath := filepath.Join(dir, ".env")

		err := godotenv.Load(envFilePath)
		if err == nil {
			// .env file found and loaded
			return nil
		}

		// Move up one directory level
		parentDir := filepath.Dir(dir)
		if parentDir == dir {
			// Reached the root directory, stop searching
			break
		}

		dir = parentDir
	}

	return errors.New(".env file not found in the project hierarchy")
}

func setRootWorkingDirectoryEnvironment() {
	absoluteRootWorkingDirectory := GetProjectRootWorkingDirectory()

	// when we `Set` a viper with string value, we should get it from viper with `viper.GetString`, elsewhere we get empty string
	viper.Set(constants.AppRootPath, absoluteRootWorkingDirectory)
}
