package environment

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"emperror.dev/errors"
	"github.com/mehdihadeli/go-food-delivery-microservices/internal/platform/constants"
	"github.com/spf13/viper"
)

func FixProjectRootWorkingDirectoryPath() {
	currentWD := currentWorkingDirectory()
	log.Printf("Current working directory is: `%s`", currentWD)

	rootDir := GetProjectRootWorkingDirectory()
	// change working directory
	if err := os.Chdir(rootDir); err != nil {
		log.Printf("error changing working directory to `%s`: %v", rootDir, err)
	}

	newWD := currentWorkingDirectory()

	log.Printf("New fixed working directory is: `%s`", newWD)
}

func currentWorkingDirectory() string {
	wd, err := os.Getwd()
	if err != nil {
		log.Printf("error getting current working directory: %v", err)
	}

	return wd
}

func absolutePath(path string) string {
	absPath, err := filepath.Abs(path)
	if err != nil {
		log.Printf("error getting absolute path of `%s`: %v", path, err)
	}

	return absPath
}

func GetProjectRootWorkingDirectory() string {
	var rootWorkingDirectory string
	// https://articles.wesionary.team/environment-variable-configuration-in-your-golang-project-using-viper-4e8289ef664d
	// when we `Set` a viper with string value, we should get it from viper with `viper.GetString`, elsewhere we get empty string
	// viper will get it from `os env` or a .env file
	pn := viper.GetString(constants.ProjectNameEnv)
	if pn != "" {
		rootWorkingDirectory = getProjectRootDirectoryFromProjectName(pn)
	} else {
		wd := currentWorkingDirectory()

		dir, err := searchRootDirectory(wd)
		if err != nil {
			log.Fatal(err)
		}

		rootWorkingDirectory = dir
	}

	return absolutePath(rootWorkingDirectory)
}

func getProjectRootDirectoryFromProjectName(pn string) string {
	// set root working directory of our app in the viper
	// https://stackoverflow.com/a/47785436/581476
	wd := currentWorkingDirectory()

	for !strings.HasSuffix(wd, pn) {
		wd = filepath.Dir(wd)
	}

	return wd
}

func searchRootDirectory(
	dir string,
) (string, error) {
	// List files and directories in the current directory
	files, err := os.ReadDir(dir)
	if err != nil {
		return "", errors.WrapIf(err, "Error reading directory")
	}

	for _, file := range files {
		if !file.IsDir() {
			fileName := file.Name()
			if strings.EqualFold(
				fileName,
				"go.mod",
			) {
				return dir, nil
			}
		}
	}

	// If no config file found in this directory, recursively search its parent
	parentDir := filepath.Dir(dir)
	if parentDir == dir {
		// We've reached the root directory, and no go.mod file was found
		return "", errors.WrapIf(err, "No go.mod file found")
	}

	return searchRootDirectory(parentDir)
}
