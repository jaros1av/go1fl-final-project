package config

import "os"

type Config struct {
	Port string
}

func Load() Config {
	return Config{
		Port: getEnv("TODO_PORT", "7540"),
	}
}

func getEnv(key, defPort string) string {
	if port := os.Getenv(key); port != "" {
		return port
	}

	return defPort
}
