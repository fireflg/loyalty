package config

import (
	"flag"
	"os"
	"strings"
)

type Config struct {
	RunAddress           string
	DatabaseURI          string
	AccrualSystemAddress string
}

func Load() *Config {
	cfg := &Config{}

	runAddress := getEnv("RUN_ADDRESS", "")
	databaseURI := getEnv("DATABASE_URI", "")
	accrualSystemAddress := getEnv("ACCRUAL_SYSTEM_ADDRESS", "")

	a := flag.String("a", "", "address and port to run service")
	d := flag.String("d", "", "database connection address")
	r := flag.String("r", "", "accrual system address")

	flag.Parse()

	if *a != "" {
		runAddress = *a
	}
	if *d != "" {
		databaseURI = *d
	}
	if *r != "" {
		accrualSystemAddress = *r
	}

	if runAddress == "" {
		runAddress = ":8080"
	}
	if databaseURI == "" {
		databaseURI = "postgres://postgres:changeme@localhost:5432/loyalty?sslmode=disable"
	}
	if accrualSystemAddress == "" {
		accrualSystemAddress = "http://localhost:8081"
	}

	cfg.RunAddress = runAddress
	cfg.DatabaseURI = databaseURI
	cfg.AccrualSystemAddress = accrualSystemAddress

	return cfg
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	value = strings.Trim(value, "\"")
	return value
}
