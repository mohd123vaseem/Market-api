package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port string
	Env  string
}

func MustLoad() *Config {

	godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		panic("Port is not set in environment variables")
	}

	env := os.Getenv("ENV")
	if env == "" {
		panic("Env is not set in environment variables")
	}
	
	return &Config{
		Port: port,
		Env:  env,
	}
}
