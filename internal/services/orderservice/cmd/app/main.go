package main

import (
	"fmt"
	"os"

	"github.com/mehdihadeli/go-food-delivery-microservices/internal/services/orderservice/internal/shared/app"
	"github.com/pterm/pterm"
	"github.com/pterm/pterm/putils"
	"github.com/spf13/cobra"
)

func newRootCmd() *cobra.Command {
	return &cobra.Command{
		Use:              "orders-microservice",
		Short:            "orders-microservice based on vertical slice architecture",
		Long:             `This is a command runner or cli for api architecture in golang.`,
		TraverseChildren: true,
		Run: func(_ *cobra.Command, _ []string) {
			app.NewApp().Run()
		},
	}
}

// https://github.com/swaggo/swag#how-to-use-it-with-gin

// @contact.name Mehdi Hadeli
// @contact.url https://github.com/mehdihadeli
// @title Orders Service Api
// @version 1.0
// @description Orders Service Api

func main() {
	err := pterm.DefaultBigText.WithLetters(
		putils.LettersFromStringWithStyle("Orders", pterm.FgLightGreen.ToStyle()),
		putils.LettersFromStringWithStyle(" Service", pterm.FgLightMagenta.ToStyle())).
		Render()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}

	err = newRootCmd().Execute()
	if err != nil {
		os.Exit(1)
	}
}
