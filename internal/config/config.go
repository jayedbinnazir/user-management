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
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "dev"
		fmt.Println("APP_ENV not set, defaulting to dev")
	}

	// 1. Base config
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./configs")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config.yaml: %w", err)
	}

	// 2. Environment-specific yaml overlay
	viper.SetConfigName("config." + env)
	if err := viper.MergeInConfig(); err != nil {
		fmt.Printf("no environment yaml for %s, using base config\n", env)
	}

	// 3. Load .env.<env> file — values go into OS env only when not already set,
	//    so actual OS env vars (injected by Docker/K8s) always win.
	envFile := ".env." + env
	envViper := viper.New()
	envViper.SetConfigFile(envFile)
	envViper.SetConfigType("env")

	if err := envViper.ReadInConfig(); err != nil {
		fmt.Printf("no env file %s\n", envFile)
	} else {
		for _, key := range envViper.AllKeys() {
			upperKey := strings.ToUpper(key)
			if os.Getenv(upperKey) == "" {
				os.Setenv(upperKey, envViper.GetString(key))
			}
		}
		fmt.Printf("loaded %s\n", envFile)
	}

	// 4. OS env vars override everything (DATABASE_PASSWORD → database.password)
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// 5. Unmarshal
	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	fmt.Println("configuration loaded successfully")
	return &cfg, nil
}
