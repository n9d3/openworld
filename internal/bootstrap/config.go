package bootstrap

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	App     AppConfig     `mapstructure:"app"`
	API     APIConfig     `mapstructure:"api"`
	Gateway GatewayConfig `mapstructure:"gateway"`
	Worker  WorkerConfig  `mapstructure:"worker"`
	Storage StorageConfig `mapstructure:"storage"`
	Auth    AuthConfig    `mapstructure:"auth"`
	Log     LogConfig     `mapstructure:"log"`
}

type AppConfig struct {
	Name string `mapstructure:"name"`
	Env  string `mapstructure:"env"`
}

type APIConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

type GatewayConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
}

type WorkerConfig struct {
	Enabled     bool `mapstructure:"enabled"`
	Concurrency int  `mapstructure:"concurrency"`
}

type StorageConfig struct {
	Driver     string `mapstructure:"driver"`
	SQLitePath string `mapstructure:"sqlite_path"`
}

type AuthConfig struct {
	AccessTokenSecret string `mapstructure:"access_token_secret"`
	AccessTokenTTL    string `mapstructure:"access_token_ttl"`
}

type LogConfig struct {
	Level string `mapstructure:"level"`
}

func LoadConfig() (*Config, error) {
	v := viper.New()

	env := getEnv()

	v.AddConfigPath("./configs")
	v.SetConfigName(fmt.Sprintf("config.%s", env))
	v.SetConfigType("yaml")

	v.SetEnvPrefix("APP")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	setDefaults(v)
	bindEnv(v)

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return &cfg, nil
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("app.name", "openworld-server")
	v.SetDefault("app.env", "local")

	v.SetDefault("api.host", "0.0.0.0")
	v.SetDefault("api.port", 8080)

	v.SetDefault("gateway.host", "0.0.0.0")
	v.SetDefault("gateway.port", 8081)

	v.SetDefault("worker.enabled", true)
	v.SetDefault("worker.concurrency", 1)

	v.SetDefault("storage.driver", "sqlite")
	v.SetDefault("storage.sqlite_path", "./saves/world_001.db")

	v.SetDefault("auth.access_token_secret", "local-secret")
	v.SetDefault("auth.access_token_ttl", "24h")

	v.SetDefault("log.level", "debug")
}

func bindEnv(v *viper.Viper) {
	keys := []string{
		"app.name",
		"app.env",

		"api.host",
		"api.port",

		"gateway.host",
		"gateway.port",

		"worker.enabled",
		"worker.concurrency",

		"storage.driver",
		"storage.sqlite_path",

		"auth.access_token_secret",
		"auth.access_token_ttl",

		"log.level",
	}

	for _, key := range keys {
		_ = v.BindEnv(key)
	}
}
