// Package config reads mock settings from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
)

// String returns the value of key or fallback if unset.
func String(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

// Int returns the integer value of key or fallback if unset.
func Int(key string, fallback int) (int, error) {
	value, ok := os.LookupEnv(key)
	if !ok {
		return fallback, nil
	}
	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", key, err)
	}
	return number, nil
}
