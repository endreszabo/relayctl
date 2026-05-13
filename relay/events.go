package relay

import "time"

// EventHandler interface for observing relay state changes and operations.
//
// EventHandler provides a way to observe and react to relay events without
// modifying the core relay logic. You can use this to:
// - Build custom logging or monitoring systems
// - Update UIs based on relay state changes
// - Trigger external actions when relays change state
// - Collect metrics about relay operations
//
// All EventHandler methods are optional - if you don't need a specific event,
// use NoOpEventHandler or implement only the methods you need.
type EventHandler interface {
	// OnStateChange is called when a relay's state changes.
	OnStateChange(relayID string, oldState, newState RelayState)

	// OnBootStart is called when a relay begins the booting process.
	OnBootStart(relayID string, bootDelay time.Duration)

	// OnBootComplete is called when a relay finishes booting and enters StateOn.
	OnBootComplete(relayID string, duration time.Duration)

	// OnShutdownScheduled is called when a shutdown is scheduled after powerOffDelay.
	OnShutdownScheduled(relayID string, delay time.Duration)

	// OnShutdownComplete is called when a relay finishes shutting down.
	OnShutdownComplete(relayID string)

	// OnDependencyStart is called when a dependency relay begins starting.
	OnDependencyStart(relayID, depID string, delay time.Duration)

	// OnLockAdded is called when a lock is added to a relay.
	OnLockAdded(relayID, lockID string)

	// OnLockRemoved is called when a lock is removed from a relay.
	// remainingLocks is the count of locks still held on the relay.
	OnLockRemoved(relayID, lockID string, remainingLocks int)
}

// NoOpEventHandler is an EventHandler that discards all events.
// Use this when you don't need to handle events, or as a base for your own
// implementation where you only override specific methods.
type NoOpEventHandler struct{}

// OnStateChange is a no-op implementation.
func (h *NoOpEventHandler) OnStateChange(relayID string, oldState, newState RelayState) {}

// OnBootStart is a no-op implementation.
func (h *NoOpEventHandler) OnBootStart(relayID string, bootDelay time.Duration) {}

// OnBootComplete is a no-op implementation.
func (h *NoOpEventHandler) OnBootComplete(relayID string, duration time.Duration) {}

// OnShutdownScheduled is a no-op implementation.
func (h *NoOpEventHandler) OnShutdownScheduled(relayID string, delay time.Duration) {}

// OnShutdownComplete is a no-op implementation.
func (h *NoOpEventHandler) OnShutdownComplete(relayID string) {}

// OnDependencyStart is a no-op implementation.
func (h *NoOpEventHandler) OnDependencyStart(relayID, depID string, delay time.Duration) {}

// OnLockAdded is a no-op implementation.
func (h *NoOpEventHandler) OnLockAdded(relayID, lockID string) {}

// OnLockRemoved is a no-op implementation.
func (h *NoOpEventHandler) OnLockRemoved(relayID, lockID string, remainingLocks int) {}
