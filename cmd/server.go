package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"onboarding-service/internal/config"
	"onboarding-service/internal/server"
)

var autoMigrate bool

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start the onboarding API server",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := config.Load()
		return server.Run(context.Background(), cfg, autoMigrate)
	},
}

func init() {
	rootCmd.AddCommand(serverCmd)
	serverCmd.Flags().BoolVar(&autoMigrate, "auto-migrate", false, "run go-migrate up before server start")
}
