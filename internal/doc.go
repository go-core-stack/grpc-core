// Package internal exists to anchor the module's internal tree.
// Some tooling expects a Go package at this path when traversing ./internal/...
// Even though the package is intentionally empty, keeping this file allows
// linters to load the subpackages without error.
package internal
