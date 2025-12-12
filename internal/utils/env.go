package utils

import (
	"os"
	"strconv"
)

func GetEnvIntOrDefault(key string, defaultValue int) int {
	if value, ok := os.LookupEnv(key); ok {
		intValue, err := strconv.Atoi(value)

		if err != nil {
			return defaultValue
		}

		return intValue
	}

	return defaultValue
}
