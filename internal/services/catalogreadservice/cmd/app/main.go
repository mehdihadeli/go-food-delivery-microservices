package main

import (
	"os"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/catalogreadservice/internal/shared/app"
	"github.com/pterm/pterm"
	"github.com/pterm/pterm/putils"
	"github.com/spf13/cobra"
)

// https://github.com/swaggo/swag#how-to-use-it-with-gin

// @contact.name Mehdi Hadeli
// @contact.url https://github.com/mehdihadeli
// @title Catalogs Read-Service Api
// @version 1.0
// @description Catalogs Read-Service Api.
func main() {
	rootCmd := &cobra.Command{
		Use:              "catalogs-read-microservices",
		Short:            "catalogs-read-microservices based on vertical slice architecture",
		Long:             `This is a command runner or cli for api architecture in golang.`,
		TraverseChildren: true,
		Run: func(_ *cobra.Command, _ []string) {
			app.NewApp().Run()
		},
	}

	if err := pterm.DefaultBigText.WithLetters(
		putils.LettersFromStringWithStyle("Catalogs", pterm.FgLightGreen.ToStyle()),
		putils.LettersFromStringWithStyle(" Read Service", pterm.FgLightMagenta.ToStyle())).
		Render(); err != nil {
		pterm.Error.Println(err)
	}

	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}
