package config

import (
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	ServerPort     string
	DatabaseURL    string
	RedisURL       string
	JWTSecret      string
	JWTExpiry      time.Duration
	Environment    string
	LogLevel       string
	LogFormat      string
	MigrationsPath string
	AdminEmail            string
	AdminUsername         string
	AdminPassword         string
	AdminName             string
	AllowedRedirectHosts  []string
}

func SetDefaults() {
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("database.url", "postgres://postgres:postgres@localhost:5432/onboarding?sslmode=disable")
	viper.SetDefault("redis.url", "redis://localhost:6379/0")
	viper.SetDefault("jwt.secret", "change-me-in-production")
	viper.SetDefault("jwt.expiry_hours", 24)
	viper.SetDefault("environment", "development")
	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.format", "")
	viper.SetDefault("migrations.path", "file://migrations")
	viper.SetDefault("admin.username", "admin")
	viper.SetDefault("admin.name", "System Admin")
	viper.SetDefault("auth.allowed_redirect_hosts", []string{"localhost", "127.0.0.1"})
}

func Load() *Config {
	jwtExpiryHours := viper.GetInt("jwt.expiry_hours")
	if jwtExpiryHours <= 0 {
		jwtExpiryHours = 24
	}

	return &Config{
		ServerPort:     viper.GetString("server.port"),
		DatabaseURL:    viper.GetString("database.url"),
		RedisURL:       viper.GetString("redis.url"),
		JWTSecret:      viper.GetString("jwt.secret"),
		JWTExpiry:      time.Duration(jwtExpiryHours) * time.Hour,
		Environment:    viper.GetString("environment"),
		LogLevel:       viper.GetString("log.level"),
		LogFormat:      viper.GetString("log.format"),
		MigrationsPath: viper.GetString("migrations.path"),
		AdminEmail:           viper.GetString("admin.email"),
		AdminUsername:        viper.GetString("admin.username"),
		AdminPassword:        viper.GetString("admin.password"),
		AdminName:            viper.GetString("admin.name"),
		AllowedRedirectHosts: viper.GetStringSlice("auth.allowed_redirect_hosts"),
	}
}

func BindEnv() {
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()
}
