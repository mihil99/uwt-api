// Package config provides application configuration management.
// Loads configuration from YAML files and environment variables.
package config

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

// Config holds the complete application configuration.
type Config struct {
	Environment string `mapstructure:"environment"`
	Server      ServerConfig
	Database    DatabaseConfig
	Obfuscation ObfuscationConfig
	Security    SecurityConfig
	Telemetry   TelemetryConfig
}

// ServerConfig holds HTTP server configuration.
type ServerConfig struct {
	Port uint `mapstructure:"port"`
}

// DatabaseConfig holds database connection configuration.
type DatabaseConfig struct {
	ConnectionString string `mapstructure:"connection_string" validate:"required"`
	PoolSize         int    `mapstructure:"pool_size" validate:"gte=0"`
}

// ObfuscationConfig holds ID obfuscation parameters.
type ObfuscationConfig struct {
	Prime uint64 `mapstructure:"prime" validate:"required"`
	Xor   uint64 `mapstructure:"xor" validate:"required"`
}

// SecurityConfig holds security-related configuration (JWT secrets, etc.).
type SecurityConfig struct {
	JWTSecret              string `mapstructure:"jwt_secret" validate:"required,min=32"`
	JWTExpirationInMinutes int    `mapstructure:"jwt_expiration_minutes" validate:"gte=1"`
}

// TelemetryConfig holds OpenTelemetry configuration.
type TelemetryConfig struct {
	Enabled          bool    `mapstructure:"enabled"`
	ServiceName      string  `mapstructure:"service_name"`
	ServiceVersion   string  `mapstructure:"service_version"`
	Environment      string  `mapstructure:"environment"`
	OTLPEndpoint     string  `mapstructure:"otlp_endpoint"`
	OTLPInsecure     bool    `mapstructure:"otlp_insecure"`
	TraceSampleRatio float64 `mapstructure:"trace_sample_ratio" validate:"gte=0,lte=1"`
}

var (
	config      *Config
	once        sync.Once
	DEVELOPMENT string
)

// Get returns the singleton Config instance.
// Loads configuration on first call using sync.Once for thread safety.
func Get() *Config {
	once.Do(func() {
		config = loadConfig()
	})
	return config
}

// getEnv returns the current application environment.
// Defaults to "development" if APPLICATION_MODE not set.
func getEnv() string {
	env := os.Getenv("APPLICATION_MODE")
	if env == "" {
		env = DEVELOPMENT
	}
	return env
}

// loadConfig reads configuration from YAML files and environment variables.
// Merges base config with environment-specific config.
// Validates configuration using struct tags.
func loadConfig() *Config {
	env := getEnv()
	_, fp, _, ok := runtime.Caller(0)
	if !ok {
		log.Fatal("Could not get current working directory")
	}
	dir := filepath.Dir(fp)
	if env != "production" {
		var filename string
		if env == DEVELOPMENT {
			filename = ".env"
		} else {
			filename = ".env." + env
		}
		err := godotenv.Load(dir + "/../../" + filename)
		if err != nil {
			log.Printf("No .env.%s file found, relying on environment variables\n", env)
		}
	}

	v := viper.New()

	// Loading base config
	v.SetConfigName("config")
	v.SetConfigType("yaml")
	v.AddConfigPath(dir)
	if err := v.ReadInConfig(); err != nil {
		log.Println("Error reading base config.yaml file:", err)
	}

	if env != DEVELOPMENT {
		v.SetConfigName("config." + env)
		if err := v.MergeInConfig(); err != nil {
			log.Println("Error reading environment config file:", err)
		}
	}

	bindings := map[string]string{
		"database.connection_string":   "DATABASE_CONNECTION_STRING",
		"obfuscation.prime":            "OBFUSCATION_PRIME",
		"obfuscation.xor":              "OBFUSCATION_XOR",
		"security.jwt_secret":          "JWT_SECRET",
		"telemetry.enabled":            "OTEL_ENABLED",
		"telemetry.service_name":       "OTEL_SERVICE_NAME",
		"telemetry.service_version":    "OTEL_SERVICE_VERSION",
		"telemetry.environment":        "OTEL_ENVIRONMENT",
		"telemetry.otlp_endpoint":      "OTEL_EXPORTER_OTLP_ENDPOINT",
		"telemetry.otlp_insecure":      "OTEL_EXPORTER_OTLP_INSECURE",
		"telemetry.trace_sample_ratio": "OTEL_TRACES_SAMPLER_ARG",
	}

	for key, envVar := range bindings {
		if err := v.BindEnv(key, envVar); err != nil {
			log.Fatalf("Error binding env variable %s: %v", envVar, err)
		}
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		log.Fatalf("Error unmarshalling config: %v", err)
	}

	validate := validator.New()
	if err := validate.Struct(cfg); err != nil {
		panic(fmt.Sprintf("Config validation failed: %v", err))
	}

	return &cfg
}
