package relay

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

// TestRelayBasicOperations tests basic relay operations without dependencies.
func TestRelayBasicOperations(t *testing.T) {
	t.Run("GetID returns relay ID", func(t *testing.T) {
		r := NewRelay("test-relay", nil)
		if got := r.GetID(); got != "test-relay" {
			t.Errorf("GetID() = %v, want %v", got, "test-relay")
		}
	})

	t.Run("GetState returns initial state", func(t *testing.T) {
		r := NewRelay("test-relay", nil)
		if got := r.GetState(); got != StateOff {
			t.Errorf("GetState() = %v, want %v", got, StateOff)
		}
	})

	t.Run("GetState changes after boot", func(t *testing.T) {
		r := NewRelay("test-relay", nil,
			WithBootDelay(50*time.Millisecond),
		)

		ctx := context.Background()
		err := r.TurnOn(ctx, "lock1")
		if err != nil {
			t.Fatalf("TurnOn() failed: %v", err)
		}

		// Wait for boot to complete
		time.Sleep(100 * time.Millisecond)

		if got := r.GetState(); got != StateOn {
			t.Errorf("GetState() after boot = %v, want %v", got, StateOn)
		}
	})
}

// TestRelayLockManagement tests lock-based control.
func TestRelayLockManagement(t *testing.T) {
	t.Run("Single lock", func(t *testing.T) {
		r := NewRelay("test-relay", nil,
			WithBootDelay(10*time.Millisecond),
			WithPowerOffDelay(50*time.Millisecond),
		)

		ctx := context.Background()

		// Turn on
		if err := r.TurnOn(ctx, "lock1"); err != nil {
			t.Fatalf("TurnOn() failed: %v", err)
		}

		// Turn off
		r.TurnOff("lock1")

		// Should still be on initially (powerOffDelay)
		time.Sleep(20 * time.Millisecond)
		if got := r.GetState(); got != StateOn {
			t.Errorf("Relay should still be ON before powerOffDelay")
		}

		// After powerOffDelay, should be off
		time.Sleep(50 * time.Millisecond)
		if got := r.GetState(); got != StateCoolingDown && got != StateOff {
			t.Errorf("Relay should be OFF or COOLING_DOWN after powerOffDelay, got %v", got)
		}
	})

	t.Run("Multiple locks", func(t *testing.T) {
		r := NewRelay("test-relay", nil,
			WithBootDelay(10*time.Millisecond),
			WithPowerOffDelay(50*time.Millisecond),
		)

		ctx := context.Background()

		// Add two locks
		if err := r.TurnOn(ctx, "lock1"); err != nil {
			t.Fatalf("TurnOn(lock1) failed: %v", err)
		}
		if err := r.TurnOn(ctx, "lock2"); err != nil {
			t.Fatalf("TurnOn(lock2) failed: %v", err)
		}

		// Release one lock - should stay on
		r.TurnOff("lock1")
		time.Sleep(20 * time.Millisecond)
		if got := r.GetState(); got != StateOn {
			t.Errorf("Relay should stay ON with remaining lock, got %v", got)
		}

		// Release second lock - should schedule shutdown
		r.TurnOff("lock2")
		time.Sleep(100 * time.Millisecond)
		if got := r.GetState(); got == StateOn {
			t.Errorf("Relay should shutdown after all locks released, got %v", got)
		}
	})

	t.Run("Idempotent TurnOn with same lock", func(t *testing.T) {
		r := NewRelay("test-relay", nil,
			WithBootDelay(10*time.Millisecond),
		)

		ctx := context.Background()

		// Turn on with same lock twice
		if err := r.TurnOn(ctx, "lock1"); err != nil {
			t.Fatalf("TurnOn() failed: %v", err)
		}
		if err := r.TurnOn(ctx, "lock1"); err != nil {
			t.Fatalf("TurnOn() second time failed: %v", err)
		}

		// Should be on
		time.Sleep(20 * time.Millisecond)
		if got := r.GetState(); got != StateOn {
			t.Errorf("GetState() = %v, want %v", got, StateOn)
		}
	})
}

// TestRelayCooldown tests cooldown period enforcement.
func TestRelayCooldown(t *testing.T) {
	r := NewRelay("test-relay", nil,
		WithBootDelay(10*time.Millisecond),
		WithCooldownPeriod(100*time.Millisecond),
		WithPowerOffDelay(10*time.Millisecond),
	)

	ctx := context.Background()

	// Turn on
	if err := r.TurnOn(ctx, "lock1"); err != nil {
		t.Fatalf("TurnOn() failed: %v", err)
	}

	// Wait for boot
	time.Sleep(20 * time.Millisecond)

	// Turn off
	r.TurnOff("lock1")

	// Wait for shutdown
	time.Sleep(30 * time.Millisecond)

	// Try to turn on again during cooldown - should fail
	err := r.TurnOn(ctx, "lock2")
	if err == nil {
		t.Fatal("TurnOn() during cooldown should fail")
	}

	cooldownErr, ok := err.(*CooldownError)
	if !ok {
		t.Fatalf("Error should be CooldownError, got %T", err)
	}

	if cooldownErr.RelayID != "test-relay" {
		t.Errorf("CooldownError.RelayID = %v, want %v", cooldownErr.RelayID, "test-relay")
	}

	if cooldownErr.Remaining > 100*time.Millisecond || cooldownErr.Remaining < 50*time.Millisecond {
		t.Errorf("CooldownError.Remaining = %v, expected ~70-90ms", cooldownErr.Remaining)
	}

	// Wait for cooldown to expire
	time.Sleep(120 * time.Millisecond)

	// Should work now
	if err := r.TurnOn(ctx, "lock2"); err != nil {
		t.Fatalf("TurnOn() after cooldown failed: %v", err)
	}
}

// TestRelayHardwareErrors tests hardware error handling.
func TestRelayHardwareErrors(t *testing.T) {
	t.Run("TurnOn hardware error", func(t *testing.T) {
		hwErr := errors.New("hardware failed")
		r := NewRelay("test-relay", nil,
			WithBootDelay(10*time.Millisecond),
			WithHardwareControl(
				func() error { return hwErr },
				func() error { return nil },
			),
		)

		ctx := context.Background()
		// TurnOn succeeds because boot process is async
		err := r.TurnOn(ctx, "lock1")

		// TurnOn should succeed (bootProcess runs in background)
		if err != nil {
			t.Fatalf("TurnOn() failed unexpectedly: %v", err)
		}

		// Wait for boot process to complete and fail
		time.Sleep(30 * time.Millisecond)

		// State should be OFF after failed boot
		if got := r.GetState(); got != StateOff {
			t.Errorf("State after failed boot = %v, want %v", got, StateOff)
		}
	})

	t.Run("TurnOff hardware error", func(t *testing.T) {
		r := NewRelay("test-relay", nil,
			WithBootDelay(10*time.Millisecond),
			WithPowerOffDelay(20*time.Millisecond),
			WithHardwareControl(
				func() error { return nil },
				func() error { return errors.New("hardware failed") },
			),
		)

		ctx := context.Background()
		if err := r.TurnOn(ctx, "lock1"); err != nil {
			t.Fatalf("TurnOn() failed: %v", err)
		}

		time.Sleep(20 * time.Millisecond)

		// Turn off - hardware error should be logged but not crash
		r.TurnOff("lock1")
		time.Sleep(40 * time.Millisecond)

		// Should still transition to cooling down despite hardware error
		if got := r.GetState(); got != StateCoolingDown && got != StateOff {
			t.Errorf("State after shutdown = %v, want COOLING_DOWN or OFF", got)
		}
	})
}

// TestRelayContextCancellation tests context cancellation.
func TestRelayContextCancellation(t *testing.T) {
	r := NewRelay("test-relay", nil,
		WithBootDelay(200*time.Millisecond),
	)

	ctx, cancel := context.WithCancel(context.Background())

	// Start boot in background
	errChan := make(chan error, 1)
	go func() {
		errChan <- r.TurnOn(ctx, "lock1")
	}()

	// Wait a bit then cancel
	time.Sleep(50 * time.Millisecond)
	cancel()

	// Should get context cancelled error
	err := <-errChan
	if err == nil {
		t.Fatal("TurnOn() should fail with cancelled context")
	}

	if err != context.Canceled {
		t.Errorf("Error = %v, want %v", err, context.Canceled)
	}
}

// TestRelayShutdownCancellation tests that shutdown is cancelled if turned on again.
func TestRelayShutdownCancellation(t *testing.T) {
	r := NewRelay("test-relay", nil,
		WithBootDelay(10*time.Millisecond),
		WithPowerOffDelay(100*time.Millisecond),
	)

	ctx := context.Background()

	// Turn on
	if err := r.TurnOn(ctx, "lock1"); err != nil {
		t.Fatalf("TurnOn() failed: %v", err)
	}

	time.Sleep(20 * time.Millisecond)

	// Turn off (schedules shutdown)
	r.TurnOff("lock1")

	// Wait a bit
	time.Sleep(30 * time.Millisecond)

	// Turn on again (should cancel shutdown)
	if err := r.TurnOn(ctx, "lock2"); err != nil {
		t.Fatalf("TurnOn() again failed: %v", err)
	}

	// Should still be ON
	if got := r.GetState(); got != StateOn {
		t.Errorf("State should be ON after cancelling shutdown, got %v", got)
	}

	// Wait for original powerOffDelay to pass
	time.Sleep(100 * time.Millisecond)

	// Should still be ON (shutdown was cancelled)
	if got := r.GetState(); got != StateOn {
		t.Errorf("State should still be ON after cancelled shutdown, got %v", got)
	}
}

// TestRelayConcurrency tests concurrent access to relay.
func TestRelayConcurrency(t *testing.T) {
	r := NewRelay("test-relay", nil,
		WithBootDelay(10*time.Millisecond),
	)

	ctx := context.Background()

	// Concurrent TurnOn calls
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(lockID string) {
			defer wg.Done()
			r.TurnOn(ctx, lockID)
		}(string(rune('a' + i)))
	}

	wg.Wait()

	// Should have 10 locks
	time.Sleep(30 * time.Millisecond)
	if r.getLockCount() != 10 {
		t.Errorf("Lock count = %d, want 10", r.getLockCount())
	}

	// Concurrent TurnOff calls
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(lockID string) {
			defer wg.Done()
			r.TurnOff(lockID)
		}(string(rune('a' + i)))
	}

	wg.Wait()

	// Should shutdown after all locks released
	time.Sleep(150 * time.Millisecond)
	if got := r.GetState(); got == StateOn {
		t.Error("Relay should be OFF after all locks released")
	}
}

// TestRelayZeroBootDelay tests relay with zero boot delay.
func TestRelayZeroBootDelay(t *testing.T) {
	r := NewRelay("test-relay", nil,
		WithBootDelay(0),
	)

	ctx := context.Background()

	// Should turn on instantly
	if err := r.TurnOn(ctx, "lock1"); err != nil {
		t.Fatalf("TurnOn() failed: %v", err)
	}

	// Wait for the async boot process to complete
	time.Sleep(10 * time.Millisecond)

	// Should be ON immediately (after brief wait for goroutine)
	if got := r.GetState(); got != StateOn {
		t.Errorf("GetState() = %v, want %v", got, StateOn)
	}
}

// TestRelayWithLogger tests logging integration.
func TestRelayWithLogger(t *testing.T) {
	logCalls := []string{}
	var mu sync.Mutex

	logger := &testLogger{
		logFunc: func(msg string, args ...any) {
			mu.Lock()
			defer mu.Unlock()
			logCalls = append(logCalls, msg)
		},
	}

	r := NewRelay("test-relay", nil,
		WithBootDelay(10*time.Millisecond),
		WithLogger(logger),
	)

	ctx := context.Background()
	r.TurnOn(ctx, "lock1")

	time.Sleep(30 * time.Millisecond)

	mu.Lock()
	hadLogs := len(logCalls) > 0
	mu.Unlock()

	if !hadLogs {
		t.Error("Expected logger to be called")
	}
}

// TestRelayWithEventHandler tests event handler integration.
func TestRelayWithEventHandler(t *testing.T) {
	handler := &testEventHandler{}

	r := NewRelay("test-relay", nil,
		WithBootDelay(10*time.Millisecond),
		WithEventHandler(handler),
	)

	ctx := context.Background()
	r.TurnOn(ctx, "lock1")

	time.Sleep(30 * time.Millisecond)

	if !handler.bootStartCalled {
		t.Error("OnBootStart should have been called")
	}
	if !handler.bootCompleteCalled {
		t.Error("OnBootComplete should have been called")
	}
	if !handler.stateChangeCalled {
		t.Error("OnStateChange should have been called")
	}
	if !handler.lockAddedCalled {
		t.Error("OnLockAdded should have been called")
	}
}

// testLogger is a mock logger for testing.
type testLogger struct {
	logFunc func(msg string, args ...any)
}

func (l *testLogger) Debug(msg string, args ...any) {
	l.logFunc("DEBUG: "+msg, args...)
}

func (l *testLogger) Info(msg string, args ...any) {
	l.logFunc("INFO: "+msg, args...)
}

func (l *testLogger) Error(msg string, args ...any) {
	l.logFunc("ERROR: "+msg, args...)
}

// testEventHandler is a mock event handler for testing.
type testEventHandler struct {
	bootStartCalled     bool
	bootCompleteCalled  bool
	stateChangeCalled   bool
	lockAddedCalled     bool
	lockRemovedCalled   bool
	shutdownCalled      bool
	shutdownScheduled   bool
	dependencyStartCalled bool
	mu sync.Mutex
}

func (h *testEventHandler) OnStateChange(relayID string, oldState, newState RelayState) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.stateChangeCalled = true
}

func (h *testEventHandler) OnBootStart(relayID string, bootDelay time.Duration) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.bootStartCalled = true
}

func (h *testEventHandler) OnBootComplete(relayID string, duration time.Duration) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.bootCompleteCalled = true
}

func (h *testEventHandler) OnShutdownScheduled(relayID string, delay time.Duration) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.shutdownScheduled = true
}

func (h *testEventHandler) OnShutdownComplete(relayID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.shutdownCalled = true
}

func (h *testEventHandler) OnDependencyStart(relayID, depID string, delay time.Duration) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.dependencyStartCalled = true
}

func (h *testEventHandler) OnLockAdded(relayID, lockID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.lockAddedCalled = true
}

func (h *testEventHandler) OnLockRemoved(relayID, lockID string, remainingLocks int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.lockRemovedCalled = true
}
