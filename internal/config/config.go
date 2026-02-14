package config

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	ServerPort       string
	ServerHost       string
	PostgresHost     string
	PostgresPort     string
	PostgresDB       string
	PostgresUser     string
	PostgresPassword string
	AuthToken        string
	JWTSecret        string
	MaxExecutionTime int
	MaxCPUTime       int
	MaxMemory        int
	WorkerCount      int
	AllowOrigin      string
}

func Load() (*Config, error) {
	configPath := os.Getenv("EXECUTOR_CONFIG_PATH")
	if configPath == "" {
		configPath = "configs/vigilant-executor.conf"
	}

	file, err := os.Open(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open config file: %w", err)
	}
	defer file.Close()

	config := &Config{
		ServerPort:       "3334",
		ServerHost:       "0.0.0.0",
		PostgresHost:     "localhost",
		PostgresPort:     "5432",
		PostgresDB:       "vigilant",
		MaxExecutionTime: 10,
		MaxCPUTime:       5,
		MaxMemory:        256,
		WorkerCount:      4,
		AllowOrigin:      "*",
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		case "SERVER_PORT":
			config.ServerPort = value
		case "SERVER_HOST":
			config.ServerHost = value
		case "POSTGRES_HOST":
			config.PostgresHost = value
		case "POSTGRES_PORT":
			config.PostgresPort = value
		case "POSTGRES_DB":
			config.PostgresDB = value
		case "POSTGRES_USER":
			config.PostgresUser = value
		case "POSTGRES_PASSWORD":
			config.PostgresPassword = value
		case "AUTHN_TOKEN":
			config.AuthToken = value
		case "JWT_SECRET":
			config.JWTSecret = value
		case "MAX_EXECUTION_TIME":
			if v, err := strconv.Atoi(value); err == nil {
				config.MaxExecutionTime = v
			}
		case "WORKER_COUNT":
			if v, err := strconv.Atoi(value); err == nil {
				config.WorkerCount = v
			}
		case "ALLOW_ORIGIN":
			config.AllowOrigin = value
		}
	}

	return config, nil
}

func (c *Config) GetDSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		c.PostgresHost,
		c.PostgresPort,
		c.PostgresUser,
		c.PostgresPassword,
		c.PostgresDB,
	)
}
