package must

import (
	"reflect"

	"github.com/DaanV2/mechanus/server/infrastructure/logging"
)

// Call executes the provided function and logs a fatal error if it returns an error.
func Call[T any](call func() (T, error)) T {
	first, err := call()
	if err != nil {
		logger := logging.Default()
		logger.Helper()
		logger.Fatal("couldn't perform call", "function", reflect.TypeFor[func() (T, error)]().Name(), "error", err)
	}

	return first
}

// Must2 executes the provided function that returns two values and logs a fatal error if it returns an error.
func Must2[T any, U any](call func() (T, U, error)) (first T, second U) {
	first, second, err := call()
	if err != nil {
		logger := logging.Default()
		logger.Helper()
		logger.Fatal("couldn't perform call", "function", reflect.TypeFor[func() (T, U, error)]().Name(), "error", err)
	}

	return first, second
}
