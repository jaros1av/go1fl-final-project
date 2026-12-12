package config

import "os"

type Config struct {
	Port     string
	DBFile   string
	Password string
}

func Load() Config {
	return Config{
		Port:     getEnv("TODO_PORT", "7540"),
		DBFile:   getEnv("TODO_DBFILE", "scheduler.db"),
		Password: getEnv("TODO_PASSWORD", "final_test_2027"),
	}
}

func getEnv(key, defVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}

	return defVal
}
