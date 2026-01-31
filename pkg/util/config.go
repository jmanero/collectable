package util

import (
	"os"
	"strconv"
	"time"
)

// Options is a helper to take the first non-zero string value from a set of candidates
func Options[T comparable](values ...T) (zero T) {
	for _, value := range values {
		if value != zero {
			return value
		}
	}

	panic("No options provided a value")
}

// ParseEnv attempts to parse a value from an environment variable string
func ParseEnv[T comparable](name string, parser func(string) (T, error)) (value T) {
	env, has := os.LookupEnv(name)
	if !has {
		return
	}

	value, err := parser(env)
	if err != nil {
		panic(err)
	}

	return
}

// DurationEnv attempts to parse a Duration string from an environment variable string
func DurationEnv(name string) time.Duration {
	return ParseEnv(name, time.ParseDuration)
}

func parseint(s string) (int, error) {
	num, err := strconv.ParseInt(s, 0, 32)
	if err != nil {
		return 0, err
	}

	return int(num), nil
}

// IntEnv attempts to parse a 32-bit int from an environment variable string
func IntEnv(name string) int {
	return ParseEnv(name, parseint)
}
