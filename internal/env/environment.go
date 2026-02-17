package env

import (
	"os"
	"strconv"
)

// GetString retrieves the value of the environment variable named by the key. If the variable is not present in the environment, it returns the defaultValue.
func GetString(key string, defaultValue string) string {
	val, exists := os.LookupEnv(key)
	if !exists {
		return defaultValue
	}
	return val
}

func GetInt(key string, defaultValue int) int {
	valStr, exists := os.LookupEnv(key)
	if !exists {
		return defaultValue
	}
	val, err := strconv.Atoi(valStr)
	if err != nil {
		return defaultValue
	}
	return val
}
