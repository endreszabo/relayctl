package relay

import (
	"testing"
	"time"
)

func TestOptions(t *testing.T) {
	t.Run("WithBootDelay", func(t *testing.T) {
		r := NewRelay("test", nil, WithBootDelay(5*time.Second))
		if r.bootDelay != 5*time.Second {
			t.Errorf("WithBootDelay() = %v, want %v", r.bootDelay, 5*time.Second)
		}
	})

	t.Run("WithCooldownPeriod", func(t *testing.T) {
		r := NewRelay("test", nil, WithCooldownPeriod(2*time.Second))
		if r.cooldownPeriod != 2*time.Second {
			t.Errorf("WithCooldownPeriod() = %v, want %v", r.cooldownPeriod, 2*time.Second)
		}
	})

	t.Run("WithPowerOffDelay", func(t *testing.T) {
		r := NewRelay("test", nil, WithPowerOffDelay(3*time.Second))
		if r.powerOffDelay != 3*time.Second {
			t.Errorf("WithPowerOffDelay() = %v, want %v", r.powerOffDelay, 3*time.Second)
		}
	})

	t.Run("WithHardwareControl", func(t *testing.T) {
		onCalled := false
		offCalled := false
		on := func() error { onCalled = true; return nil }
		off := func() error { offCalled = true; return nil }

		r := NewRelay("test", nil, WithHardwareControl(on, off))

		// Call the hardware functions
		r.hardwareTurnOn()
		r.hardwareTurnOff()

		if !onCalled {
			t.Error("hardwareTurnOn was not called")
		}
		if !offCalled {
			t.Error("hardwareTurnOff was not called")
		}
	})

	t.Run("WithDependencies", func(t *testing.T) {
		dep1 := NewRelay("dep1", nil)
		dep2 := NewRelay("dep2", nil)

		r := NewRelay("test", nil, WithDependencies(dep1, dep2))

		if len(r.dependencies) != 2 {
			t.Errorf("WithDependencies() returned %d dependencies, want 2", len(r.dependencies))
		}
	})

	t.Run("WithLogger", func(t *testing.T) {
		logger := &NoOpLogger{}
		r := NewRelay("test", nil, WithLogger(logger))

		if r.logger != logger {
			t.Error("WithLogger() did not set the logger")
		}
	})

	t.Run("WithEventHandler", func(t *testing.T) {
		handler := &NoOpEventHandler{}
		r := NewRelay("test", nil, WithEventHandler(handler))

		if r.eventHandler != handler {
			t.Error("WithEventHandler() did not set the event handler")
		}
	})

	t.Run("WithController", func(t *testing.T) {
		controller := &NoOpController{}
		r := NewRelay("test", nil, WithController(controller))

		if r.controller != controller {
			t.Error("WithController() did not set the controller")
		}
	})

	t.Run("Default values", func(t *testing.T) {
		r := NewRelay("test", nil)

		if r.bootDelay != 0 {
			t.Errorf("default bootDelay = %v, want 0", r.bootDelay)
		}
		if r.cooldownPeriod != 0 {
			t.Errorf("default cooldownPeriod = %v, want 0", r.cooldownPeriod)
		}
		if r.powerOffDelay != 0 {
			t.Errorf("default powerOffDelay = %v, want 0", r.powerOffDelay)
		}
		if r.logger == nil {
			t.Error("default logger should be NoOpLogger, not nil")
		}
		if r.eventHandler == nil {
			t.Error("default eventHandler should be NoOpEventHandler, not nil")
		}
	})

	t.Run("Multiple options", func(t *testing.T) {
		r := NewRelay("test", nil,
			WithBootDelay(1*time.Second),
			WithCooldownPeriod(2*time.Second),
			WithPowerOffDelay(3*time.Second),
		)

		if r.bootDelay != 1*time.Second {
			t.Errorf("bootDelay = %v, want %v", r.bootDelay, 1*time.Second)
		}
		if r.cooldownPeriod != 2*time.Second {
			t.Errorf("cooldownPeriod = %v, want %v", r.cooldownPeriod, 2*time.Second)
		}
		if r.powerOffDelay != 3*time.Second {
			t.Errorf("powerOffDelay = %v, want %v", r.powerOffDelay, 3*time.Second)
		}
	})
}

func TestNewRelayPanicWithEmptyID(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("NewRelay() should panic with empty id")
		}
	}()

	NewRelay("", nil)
}
