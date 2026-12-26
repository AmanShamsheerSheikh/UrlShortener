package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	POSTGRES_HOST               string
	POSTGRES_USER               string
	POSTGRES_PASSWORD           string
	POSTGRES_DB                 string
	POSTGRES_PORT               int
	SSL_MODE                    string
	PGBOUNCER_POOL_MODE         string
	PGBOUNCER_MAX_CLIENT_CONN   int
	PGBOUNCER_DEFAULT_POOL_SIZE int
}

func LoadConfig() (Config, error) {

	var config Config

	if err := godotenv.Load(); err != nil {
		log.Fatalf("error loading .env file: %v", err)
		return config, err
	}

	postgresPort, portErr := strconv.Atoi(os.Getenv("POSTGRES_PORT"))

	if portErr != nil {
		fmt.Printf("Error in loading max client conn config")
		return config, portErr
	}

	maxClientConn, maxConnErr := strconv.Atoi(os.Getenv("PGBOUNCER_MAX_CLIENT_CONN"))

	if maxConnErr != nil {
		fmt.Printf("Error in loading max client conn config")
		return config, maxConnErr
	}

	maxPoolSize, maxPoolErr := strconv.Atoi(os.Getenv("PGBOUNCER_DEFAULT_POOL_SIZE"))

	if maxPoolErr != nil {
		fmt.Printf("Error in loading max pool size config")
		return config, maxPoolErr
	}

	config = Config{
		POSTGRES_HOST:               os.Getenv("POSTGRES_HOST"),
		POSTGRES_USER:               os.Getenv("POSTGRES_USER"),
		POSTGRES_PASSWORD:           os.Getenv("POSTGRES_PASSWORD"),
		POSTGRES_DB:                 os.Getenv("POSTGRES_DB"),
		POSTGRES_PORT:               postgresPort,
		SSL_MODE:                    os.Getenv("SSL_MODE"),
		PGBOUNCER_POOL_MODE:         os.Getenv("PGBOUNCER_POOL_MODE"),
		PGBOUNCER_MAX_CLIENT_CONN:   maxClientConn,
		PGBOUNCER_DEFAULT_POOL_SIZE: maxPoolSize,
	}

	fmt.Println("Local server config: ", config)

	return config, nil
}
