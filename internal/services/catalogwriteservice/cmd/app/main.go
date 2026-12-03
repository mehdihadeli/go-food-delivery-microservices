package main

import (
	"fmt"
	"os"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogwriteservice/internal/shared/app"
	"github.com/pterm/pterm"
	"github.com/pterm/pterm/putils"
	"github.com/spf13/cobra"
)

// https://github.com/swaggo/swag#how-to-use-it-with-gin

// @contact.name Mehdi Hadeli
// @contact.url https://github.com/mehdihadeli
// @title Catalogs Write-Service Api
// @version 1.0
// @description Catalogs Write-Service Api.
func main() {
	rootCmd := &cobra.Command{
		Use:              "catalogs-write-microservice",
		Short:            "catalogs-write-microservice based on vertical slice architecture",
		Long:             `This is a command runner or cli for api architecture in golang.`,
		TraverseChildren: true,
		Run: func(_ *cobra.Command, _ []string) {
			app.NewApp().Run()
		},
	}

	if err := pterm.DefaultBigText.WithLetters(
		putils.LettersFromStringWithStyle("Catalogs", pterm.FgLightGreen.ToStyle()),
		putils.LettersFromStringWithStyle(" Write Service", pterm.FgLightMagenta.ToStyle())).
		Render(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
