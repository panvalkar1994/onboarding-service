package cmd

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"onboarding-service/internal/config"
	"onboarding-service/internal/logging"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "onboarding-service",
	Short: "Onboarding service CLI",
	Long:  "Run the onboarding API server and database migrations.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: configs/config.yaml)")
}

func initConfig() {
	config.BindEnv()
	config.SetDefaults()

	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath("configs")
	}

	if err := viper.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			cobra.CheckErr(err)
		}
	}

	logging.Setup(
		viper.GetString("log.level"),
		viper.GetString("log.format"),
		viper.GetString("environment"),
	)

	if viper.ConfigFileUsed() != "" {
		slog.Info("config loaded", "file", viper.ConfigFileUsed())
	}
}
