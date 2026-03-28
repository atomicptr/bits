package bits

import (
	"os"
	"strconv"
)

// GetEnv retrieves an environment variable by `name`, returns `fallback` if it wasn't set
func GetEnv(name, fallback string) string {
	if val, ok := os.LookupEnv(name); ok {
		return val
	}

	return fallback
}

// GetEnvInt retrieves an environment variable by `name`, returns `fallback` if it wasn't set or couldn't be parsed to int
func GetEnvInt(name string, fallback int) int {
	if strval, ok := os.LookupEnv(name); ok {
		val, err := strconv.Atoi(strval)
		if err != nil {
			return fallback
		}

		return val
	}

	return fallback
}

// GetEnvFloat64 retrieves an environment variable by `name`, returns `fallback` if it wasn't set or couldn't be parsed into float64
func GetEnvFloat64(name string, fallback float64) float64 {
	if strval, ok := os.LookupEnv(name); ok {
		val, err := strconv.ParseFloat(strval, 64)
		if err != nil {
			return fallback
		}

		return val
	}

	return fallback
}

// GetEnvBool retrieves an environment variable by `name`, returns `fallback` if it wasn't set or couldn't be parsed into bool
func GetEnvBool(name string, fallback bool) bool {
	if strval, ok := os.LookupEnv(name); ok {
		val, err := strconv.ParseBool(strval)
		if err != nil {
			return fallback
		}

		return val
	}

	return fallback
}
