package config

import "os"

type Config struct {
	Port   string
	DBFile string
}

func Load() Config {
	return Config{
		Port:   getEnv("TODO_PORT", "7540"),
		DBFile: getEnv("TODO_DBFILE", "scheduler.db"),
	}
}

func getEnv(key, defVal string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}

	return defVal
}
