package relay

import (
	"errors"
	"testing"
	"time"
)

func TestCooldownError(t *testing.T) {
	err := &CooldownError{
		RelayID:   "test-relay",
		Remaining: 5 * time.Second,
	}

	expected := "relay test-relay is in cooldown, 5s remaining"
	if got := err.Error(); got != expected {
		t.Errorf("CooldownError.Error() = %v, want %v", got, expected)
	}

	if !IsCooldownError(err) {
		t.Error("IsCooldownError() should return true for CooldownError")
	}

	otherErr := errors.New("other error")
	if IsCooldownError(otherErr) {
		t.Error("IsCooldownError() should return false for non-CooldownError")
	}
}

func TestDependencyError(t *testing.T) {
	underlyingErr := errors.New("underlying error")
	err := &DependencyError{
		RelayID: "parent-relay",
		DepID:   "dep-relay",
		Err:     underlyingErr,
	}

	expected := "relay parent-relay: dependency dep-relay failed: underlying error"
	if got := err.Error(); got != expected {
		t.Errorf("DependencyError.Error() = %v, want %v", got, expected)
	}

	if !IsDependencyError(err) {
		t.Error("IsDependencyError() should return true for DependencyError")
	}

	// Test Unwrap
	if unwrapped := errors.Unwrap(err); unwrapped != underlyingErr {
		t.Errorf("DependencyError.Unwrap() = %v, want %v", unwrapped, underlyingErr)
	}

	// Test with empty DepID
	err2 := &DependencyError{
		RelayID: "parent-relay",
		Err:     underlyingErr,
	}
	expected2 := "relay parent-relay: dependency failed: underlying error"
	if got := err2.Error(); got != expected2 {
		t.Errorf("DependencyError.Error() (no DepID) = %v, want %v", got, expected2)
	}

	otherErr := errors.New("other error")
	if IsDependencyError(otherErr) {
		t.Error("IsDependencyError() should return false for non-DependencyError")
	}
}
