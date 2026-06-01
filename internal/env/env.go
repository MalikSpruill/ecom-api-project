package env

import "os"

// GetString returns the value of the environment variable named by the key.
// If the variable is present in the environment the value (which may be empty) is returned.
// Otherwise it returns the specified fallback value.
// Ideally, if environment variables are not set for production apps, the app should prioritize a fail fast approach
func GetString(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}

	return fallback
}
