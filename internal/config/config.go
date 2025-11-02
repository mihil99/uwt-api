package config

import (
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	Environment string
	Server      ServerConfig
	Database    DatabaseConfig
	Obfuscation ObfuscationConfig
}

type ServerConfig struct {
	Port uint
}

type DatabaseConfig struct {
	ConnectionString string
	PoolSize         int
}

type ObfuscationConfig struct {
	Prime uint64
	Xor   uint64
}

var (
	config *Config
	once   sync.Once
)

func Get() *Config {
	once.Do(func() {
		config = loadConfig()
	})
	return config
}

func getEnv() string {
	env := os.Getenv("APPLICATION_MODE")
	if env == "" {
		env = "development"
	}
	return env
}

func loadConfig() *Config {
	env := getEnv()
	_, fp, _, ok := runtime.Caller(0)
	if !ok {
		log.Fatal("Could not get current working directory")
	}
	dir := filepath.Dir(fp)
	if env != "production" {
		var filename string
		if env == "development" {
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

	v.SetConfigName("config." + env)
	if err := v.MergeInConfig(); err != nil {
		log.Println("Error reading environment config file:", err)
	}

	bindings := map[string]string{
		"Database.ConnectionString": "DATABASE_CONNECTION_STRING",
		"Obfuscation.Prime":         "OBFUSCATION_PRIME",
		"Obfuscation.Xor":           "OBFUSCATION_XOR",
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

	return &cfg
}
