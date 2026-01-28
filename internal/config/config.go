package config

import (
	"os"
	"strconv"
)

type Config struct {
	Port       string
	JWTSecret  string
	Env        string
	RatePerMin int
}

func Load() Config {
	port := getenv("PORT", "8080")
	secret := getenv("JWT_SECRET", "dev-secret-change-me")
	env := getenv("APP_ENV", "dev")
	rpm := getenvInt("RATE_PER_MIN", 120)

	return Config{
		Port:       port,
		JWTSecret:  secret,
		Env:        env,
		RatePerMin: rpm,
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func getenvInt(k string, def int) int {
	v := os.Getenv(k)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
