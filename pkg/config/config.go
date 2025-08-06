package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	HTTPPort       string
	GRPCPort       string
	GRPCHost       string
	DBHost         string
	DBUser         string
	DBPassword     string
	DBName         string
	DBPort         int
	StorageBackend string

	REDISHost string
	REDISPort string

	CacheBackend string
}

func LoadConfig(jsonPath string) (*Config, error) {
	v := viper.New()

	// Support .env overrides
	v.AutomaticEnv()
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Load JSON config file
	v.SetConfigFile(jsonPath)
	v.SetConfigType("json")

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	cfg := &Config{
		HTTPPort:       v.GetString("http_port"),
		GRPCPort:       v.GetString("grpc_port"),
		GRPCHost:       v.GetString("grpc_host"),
		DBHost:         v.GetString("db_host"),
		DBUser:         v.GetString("db_user"),
		DBPassword:     v.GetString("db_password"),
		DBName:         v.GetString("db_name"),
		DBPort:         v.GetInt("db_port"),
		StorageBackend: v.GetString("storage_backend"),

		REDISHost: v.GetString("REDIS_HOST"),
		REDISPort: v.GetString("REDIS_PORT"),
	}

	if cfg.DBHost == "" {
		if v.GetBool("running_in_docker") {
			cfg.DBHost = "db"
		} else {
			cfg.DBHost = "localhost"
		}
	}

	// Optional: Set default Redis values if missing
	if cfg.REDISHost == "" {
		cfg.REDISHost = "localhost"
	}
	if cfg.REDISPort == "" {
		cfg.REDISPort = "6379"
	}

	cfg.CacheBackend = v.GetString("CACHE_BACKEND")
	if cfg.CacheBackend == "" {
		cfg.CacheBackend = "redis" // default fallback
	}

	return cfg, nil
}
