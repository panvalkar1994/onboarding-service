package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"onboarding-service/internal/config"
	"onboarding-service/internal/database"
)

var (
	migrateStepsCount int
	migrateForceVer   int
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Database migration commands",
	Long:  "Run go-migrate operations against the configured database.",
}

func init() {
	rootCmd.AddCommand(migrateCmd)

	migrateCmd.AddCommand(
		newMigrateUpCmd(),
		newMigrateDownCmd(),
		newMigrateStepsCmd(),
		newMigrateForceCmd(),
	)
}

func newMigrateUpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "up",
		Short: "Apply all up migrations",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.Load()
			return database.MigrateUp(cfg.DatabaseURL, cfg.MigrationsPath)
		},
	}
}

func newMigrateDownCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "down",
		Short: "Revert all migrations",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.Load()
			return database.MigrateDown(cfg.DatabaseURL, cfg.MigrationsPath)
		},
	}
}

func newMigrateStepsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "steps",
		Short: "Run a fixed number of migration steps (positive or negative)",
		RunE: func(cmd *cobra.Command, args []string) error {
			if migrateStepsCount == 0 {
				return fmt.Errorf("--count cannot be zero")
			}
			cfg := config.Load()
			return database.MigrateSteps(cfg.DatabaseURL, cfg.MigrationsPath, migrateStepsCount)
		},
	}
	cmd.Flags().IntVar(&migrateStepsCount, "count", 1, "number of migration steps to run")
	return cmd
}

func newMigrateForceCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "force",
		Short: "Force migration version in schema_migrations table",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg := config.Load()
			return database.MigrateForce(cfg.DatabaseURL, cfg.MigrationsPath, migrateForceVer)
		},
	}
	cmd.Flags().IntVar(&migrateForceVer, "version", 0, "migration version to force")
	_ = cmd.MarkFlagRequired("version")
	return cmd
}
