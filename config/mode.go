package config

import "testing"

// IsProduction reports whether the app may contact real users.
// Any mode other than "production", and any `go test` run, returns false.
func IsProduction() bool {
	return APP_MODE == "production" && !testing.Testing()
}
