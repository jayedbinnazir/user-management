package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	JWT      JWTConfig      `mapstructure:"jwt"`
}

type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port string `mapstructure:"port"`
}

type JWTConfig struct {
	Secret  string `mapstructure:"secret"`
	Expires string `mapstructure:"expires"`
}

type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Name     string `mapstructure:"name"`
	DbSsl    bool   `mapstructure:"dbssl"`
}

func ConfigLoader() (*Config, error) {

	// Default environment
	env := os.Getenv("APP_ENV")

	if env == "" {
		env = "dev"
		fmt.Println("⚠️ APP_ENV not set, defaulting to dev")
	}

	// ==================================================
	// 1. Base Config (config.yaml)
	// ==================================================

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config.yaml: %w", err)
	}

	// ==================================================
	// 2. Environment Specific YAML
	// config.dev.yaml / config.prod.yaml
	// ==================================================

	viper.SetConfigName("config." + env)

	if err := viper.MergeInConfig(); err != nil {
		fmt.Printf("⚠️ No environment yaml found for %s\n", env)
	}

	// ==================================================
	// 3. Load .env.dev / .env.prod
	// ==================================================

	envFile := ".env." + env

	envViper := viper.New()

	envViper.SetConfigFile(envFile)
	envViper.SetConfigType("env")

	if err := envViper.ReadInConfig(); err != nil {
		fmt.Printf("⚠️ No env file found: %s\n", envFile)
	} else {

		// Merge all env file values into main viper

		for _, key := range envViper.AllKeys() {
			nestedKey := strings.ReplaceAll(strings.ToLower(key), "_", ".")
			fmt.Println(nestedKey)
			viper.Set(nestedKey, envViper.Get(key))
		}

		fmt.Printf("✅ Loaded %s\n", envFile)
	}

	// // ==================================================
	// // 4. Environment Variables Override Everything
	// // ==================================================

	viper.SetEnvKeyReplacer(
		strings.NewReplacer(".", "_"),
	)

	viper.AutomaticEnv()

	// ==================================================
	// 5. Unmarshal
	// ==================================================

	var cfg Config

	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf(
			"failed to unmarshal config: %w",
			err,
		)
	}

	fmt.Println("✅ Configuration loaded successfully")

	return &cfg, nil
}
