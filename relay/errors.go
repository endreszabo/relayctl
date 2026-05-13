package relay

import (
	"fmt"
	"time"
)

// CooldownError is returned when attempting to turn on a relay that is in cooldown period.
type CooldownError struct {
	// RelayID is the identifier of the relay in cooldown.
	RelayID string

	// Remaining is the duration remaining before the relay can be turned on again.
	Remaining time.Duration
}

// Error returns the error message.
func (e *CooldownError) Error() string {
	return fmt.Sprintf("relay %s is in cooldown, %v remaining", e.RelayID, e.Remaining.Round(time.Second))
}

// IsCooldownError checks if an error is a CooldownError.
func IsCooldownError(err error) bool {
	_, ok := err.(*CooldownError)
	return ok
}

// DependencyError is returned when a dependency fails to start.
type DependencyError struct {
	// RelayID is the identifier of the relay that depends on the failed dependency.
	RelayID string

	// DepID is the identifier of the dependency that failed.
	DepID string

	// Err is the underlying error from the dependency.
	Err error
}

// Error returns the error message.
func (e *DependencyError) Error() string {
	if e.DepID != "" {
		return fmt.Sprintf("relay %s: dependency %s failed: %v", e.RelayID, e.DepID, e.Err)
	}
	return fmt.Sprintf("relay %s: dependency failed: %v", e.RelayID, e.Err)
}

// Unwrap returns the underlying error for error wrapping/unwrap support.
func (e *DependencyError) Unwrap() error {
	return e.Err
}

// IsDependencyError checks if an error is a DependencyError.
func IsDependencyError(err error) bool {
	_, ok := err.(*DependencyError)
	return ok
}
