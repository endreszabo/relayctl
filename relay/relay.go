package relay

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

// Relay represents a controllable relay with dependencies and state management.
//
// State machine:
//
//	StateOff → StateBooting → StateOn → [locks empty, wait powerOffDelay] → StateCoolingDown → StateOff
//
// Relays support:
// - Dependency management with optimized boot timing
// - Lock-based control (multiple users can hold locks)
// - Cooldown periods to prevent rapid cycling
// - Configurable hardware control functions
// - Event handlers for observing state changes
// - Custom loggers
type Relay struct {
	// id is the unique identifier for this relay.
	id string

	// controller is the optional controller for centralized management.
	controller Controller

	// state is the current state of the relay.
	state RelayState

	// locks tracks active locks on this relay (lockID -> lock time).
	locks map[string]time.Time

	// bootDelay is the time required for the relay to boot.
	bootDelay time.Duration

	// cooldownPeriod is the minimum time to wait after turning off before turning on again.
	cooldownPeriod time.Duration

	// powerOffDelay is the delay to wait before actually powering off after the last lock is released.
	powerOffDelay time.Duration

	// lastTurnedOff is the time when the relay was last turned off.
	lastTurnedOff time.Time

	// bootStartTime is when the current boot process started.
	bootStartTime time.Time

	// shutdownTimer is the timer for delayed shutdown.
	shutdownTimer *time.Timer

	// shutdownStopCh is used to cancel a pending shutdown.
	shutdownStopCh chan struct{}

	// pendingDepReleases are lockIDs to release from dependencies when shutdown completes.
	pendingDepReleases []string

	// dependencies are relays that must be on before this relay can boot.
	dependencies []*Relay

	// logger is the logger for this relay.
	logger Logger

	// eventHandler is the event handler for this relay.
	eventHandler EventHandler

	// hardwareTurnOn is the hardware function for turning on the relay.
	hardwareTurnOn func() error

	// hardwareTurnOff is the hardware function for turning off the relay.
	hardwareTurnOff func() error

	mu sync.Mutex
}

// NewRelay creates a new relay with the specified configuration.
//
// The id parameter is required and must be non-empty.
// The controller parameter is optional - pass nil if not needed.
// Use the With* options to configure the relay.
//
// Example:
//
//	network := relay.NewRelay("network", nil,
//	    relay.WithBootDelay(30*time.Second),
//	    relay.WithCooldownPeriod(2*time.Second),
//	    relay.WithHardwareControl(turnOn, turnOff),
//	)
//
//	computer := relay.NewRelay("computer", nil,
//	    relay.WithBootDelay(25*time.Second),
//	    relay.WithDependencies(network),
//	)
func NewRelay(id string, controller Controller, opts ...Option) *Relay {
	if id == "" {
		panic("relay id cannot be empty")
	}

	r := &Relay{
		id:              id,
		controller:      controller,
		state:           StateOff,
		locks:           make(map[string]time.Time),
		logger:          &NoOpLogger{},
		eventHandler:    &NoOpEventHandler{},
		hardwareTurnOn:  func() error { return nil },
		hardwareTurnOff: func() error { return nil },
	}

	for _, opt := range opts {
		opt(r)
	}

	return r
}

// TurnOn turns on the relay with optimized dependency timing.
// If the relay is already on, it returns immediately.
// If the relay has dependencies, they will be turned on first with optimized timing.
//
// The lockID is used to track which "user" or process requested the relay.
// Multiple locks can be held simultaneously. The relay will only turn off
// after all locks are released.
//
// Returns an error if:
// - The relay is in cooldown period
// - A dependency fails to start
// - The context is cancelled
func (r *Relay) TurnOn(ctx context.Context, lockID string) error {
	// Track which dependencies we successfully locked for rollback
	var lockedDeps []*Relay
	var rollbackMu sync.Mutex

	// Helper to add to rollback list
	addToRollback := func(dep *Relay) {
		rollbackMu.Lock()
		lockedDeps = append(lockedDeps, dep)
		rollbackMu.Unlock()
	}

	// Rollback function if anything fails
	rollback := func() {
		rollbackMu.Lock()
		deps := make([]*Relay, len(lockedDeps))
		copy(deps, lockedDeps)
		rollbackMu.Unlock()

		for _, dep := range deps {
			dep.TurnOff(lockID)
		}
		// Also rollback the main relay if we locked it
		r.TurnOff(lockID)
	}

	// Create a cancellable context for dependencies
	depCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	// Turn on dependencies with optimized timing
	if len(r.dependencies) > 0 {
		// Track boot info for dependencies
		type depBoot struct {
			relay   *Relay
			startAt time.Duration
		}
		depBoots := make([]depBoot, 0, len(r.dependencies))
		var depBootsMu sync.Mutex

		g, gctx := errgroup.WithContext(depCtx)

		for _, dep := range r.dependencies {
			dep := dep
			g.Go(func() error {
				// Check if context already cancelled
				select {
				case <-gctx.Done():
					return gctx.Err()
				default:
				}

				// Start the dependency booting
				needsWait, err := dep.addLock(lockID)
				if err != nil {
					return fmt.Errorf("dependency %s failed to start: %w", dep.id, err)
				}
				addToRollback(dep)

				// If doesn't need wait, dependency was already on
				if !needsWait {
					return nil
				}

				// Calculate optimal wait time based on dependency's remaining boot time
				dep.mu.Lock()
				depState := dep.state
				depBootStart := dep.bootStartTime
				depBootDelay := dep.bootDelay
				dep.mu.Unlock()

				var optimalWait time.Duration

				if depState == StateBooting {
					// Dependency is already booting - calculate based on remaining time
					elapsed := time.Since(depBootStart)
					remaining := depBootDelay - elapsed

					if remaining < 0 {
						remaining = 0 // Should be done soon
					}

					// We want to finish when dependency finishes
					optimalWait = remaining - r.bootDelay

					if optimalWait < 0 {
						optimalWait = 0
					}

					r.logger.Debug("Relay %s: parent %s already booting for %v, remaining %v, optimal start in %v",
						r.id, dep.id, elapsed.Round(100*time.Millisecond),
						remaining.Round(100*time.Millisecond),
						optimalWait.Round(100*time.Millisecond))
				} else {
					// Dependency just started or will start - use full boot delay
					optimalWait = depBootDelay - r.bootDelay

					if optimalWait < 0 {
						optimalWait = 0
					}

					if optimalWait > 0 {
						r.logger.Debug("Relay %s will start in %v (parent %s boots in %v, own boot %v)",
							r.id, optimalWait.Round(100*time.Millisecond),
							dep.id, depBootDelay.Round(100*time.Millisecond),
							r.bootDelay.Round(100*time.Millisecond))
					} else {
						r.logger.Debug("Relay %s starting immediately alongside %s", r.id, dep.id)
					}
				}

				// Notify event handler
				r.eventHandler.OnDependencyStart(r.id, dep.id, optimalWait)

				// Store the boot info for later waiting
				depBootsMu.Lock()
				depBoots = append(depBoots, depBoot{
					relay:   dep,
					startAt: optimalWait,
				})
				depBootsMu.Unlock()

				return nil
			})
		}

		// Wait for all dependency setup to complete
		if err := g.Wait(); err != nil {
			r.logger.Error("Dependency setup failed for %s: %v", r.id, err)
			rollback()
			return &DependencyError{RelayID: r.id, Err: err}
		}

		// Now wait the optimal time for each dependency
		g2, gctx2 := errgroup.WithContext(depCtx)

		for _, db := range depBoots {
			db := db
			g2.Go(func() error {
				if db.startAt > 0 {
					// Wait until the optimal start time
					select {
					case <-time.After(db.startAt):
						// Time to start our boot!
						return nil
					case <-gctx2.Done():
						return gctx2.Err()
					}
				}
				// If startAt <= 0, we start immediately
				return nil
			})
		}

		// Wait for all optimal timing to complete
		if err := g2.Wait(); err != nil {
			r.logger.Error("Dependency timing failed for %s: %v", r.id, err)
			rollback()
			return &DependencyError{RelayID: r.id, Err: err}
		}

		// Before starting our boot, verify dependencies haven't failed
		for _, db := range depBoots {
			db.relay.mu.Lock()
			state := db.relay.state
			bootStart := db.relay.bootStartTime
			bootDelay := db.relay.bootDelay
			db.relay.mu.Unlock()

			// Check if dependency boot should be complete by now
			if state == StateBooting {
				elapsed := time.Since(bootStart)
				if elapsed >= bootDelay {
					// Boot time elapsed but still in booting state - might have failed
					// Check state again after a small delay
					time.Sleep(10 * time.Millisecond)
					db.relay.mu.Lock()
					state = db.relay.state
					db.relay.mu.Unlock()

					if state != StateOn {
						err := fmt.Errorf("dependency %s failed (state: %v)", db.relay.id, state)
						r.logger.Error("%v", err)
						rollback()
						return &DependencyError{RelayID: r.id, DepID: db.relay.id, Err: err}
					}
				}
			}
		}
	}

	// Check context before proceeding
	select {
	case <-ctx.Done():
		r.logger.Debug("Context cancelled for %s before turning on", r.id)
		rollback()
		return ctx.Err()
	default:
	}

	// Attempt to turn on the relay itself
	needsWait, err := r.addLock(lockID)
	if err != nil {
		rollback()
		return err
	}

	// If doesn't need wait, relay was already on, return immediately
	if !needsWait {
		r.logger.Debug("Relay %s already ON (locks: %d)", r.id, r.getLockCount())
		return nil
	}

	// Wait for boot to complete (time-based)
	r.mu.Lock()
	bootStart := r.bootStartTime
	bootDelay := r.bootDelay
	r.mu.Unlock()

	elapsed := time.Since(bootStart)
	remaining := bootDelay - elapsed

	if remaining > 0 {
		select {
		case <-time.After(remaining):
			return nil
		case <-ctx.Done():
			r.logger.Debug("Context cancelled for %s during boot", r.id)
			rollback()
			return ctx.Err()
		}
	}

	return nil
}

// TurnOff removes a lock and schedules shutdown if no locks remain.
// If this was the last lock, the relay will shut down after powerOffDelay.
// Dependencies are released only after the shutdown completes.
func (r *Relay) TurnOff(lockID string) {
	r.mu.Lock()

	// Check if lock exists
	if _, exists := r.locks[lockID]; !exists {
		r.mu.Unlock()
		return // Lock doesn't exist, nothing to do
	}

	// Remove the lock
	delete(r.locks, lockID)
	lockCount := len(r.locks)

	r.logger.Debug("Relay %s lock removed, remaining locks: %d", r.id, lockCount)
	r.eventHandler.OnLockRemoved(r.id, lockID, lockCount)

	if lockCount > 0 {
		// Still have other locks, safe to release dependencies immediately
		r.mu.Unlock()
		for _, dep := range r.dependencies {
			dep.TurnOff(lockID)
		}
	} else {
		// Last lock removed - schedule shutdown but defer dependency release
		r.pendingDepReleases = append(r.pendingDepReleases, lockID)

		// Schedule delayed shutdown
		r.shutdownStopCh = make(chan struct{})
		stopCh := r.shutdownStopCh

		r.logger.Debug("Relay %s scheduled for shutdown in %v", r.id, r.powerOffDelay)
		r.eventHandler.OnShutdownScheduled(r.id, r.powerOffDelay)

		r.mu.Unlock()

		go r.delayedShutdown(stopCh)
	}
}

// addLock adds a lock to the relay and handles state transitions.
// Returns true if caller needs to wait for boot, false if already on.
func (r *Relay) addLock(lockID string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if this lock already exists (idempotent)
	if _, exists := r.locks[lockID]; exists {
		// Lock already held, return immediately
		if r.state == StateOn {
			return false, nil
		}
		if r.state == StateBooting {
			return true, nil // Need to wait
		}
		// Shouldn't happen, but handle gracefully
		return false, nil
	}

	// Check cooldown period - THE ONLY REAL FAILURE CASE
	if r.state == StateCoolingDown {
		timeSinceOff := time.Since(r.lastTurnedOff)
		if timeSinceOff < r.cooldownPeriod {
			remaining := r.cooldownPeriod - timeSinceOff
			return false, &CooldownError{RelayID: r.id, Remaining: remaining}
		}
		// Cooldown expired
		oldState := r.state
		r.state = StateOff
		r.eventHandler.OnStateChange(r.id, oldState, r.state)
	}

	// Cancel any pending shutdown
	if r.shutdownStopCh != nil {
		close(r.shutdownStopCh)
		r.shutdownStopCh = nil
	}
	if r.shutdownTimer != nil {
		r.shutdownTimer.Stop()
		r.shutdownTimer = nil
	}

	// Add lock
	r.locks[lockID] = time.Now()
	r.eventHandler.OnLockAdded(r.id, lockID)

	// If already on or booting, return appropriate wait flag
	if r.state == StateOn {
		return false, nil
	}

	if r.state == StateBooting {
		return true, nil
	}

	// Need to turn on - transition to booting
	oldState := r.state
	r.state = StateBooting
	r.bootStartTime = time.Now()
	r.eventHandler.OnStateChange(r.id, oldState, r.state)

	r.logger.Debug("Relay %s turning ON (locks: %d, bootDelay: %v)", r.id, len(r.locks), r.bootDelay)
	r.eventHandler.OnBootStart(r.id, r.bootDelay)

	// Start boot process in background
	go r.bootProcess()

	return true, nil
}

// bootProcess handles the actual boot sequence.
func (r *Relay) bootProcess() {
	// Call hardware turn on
	if err := r.hardwareTurnOn(); err != nil {
		r.logger.Error("Hardware error turning on %s: %v", r.id, err)
		r.mu.Lock()
		oldState := r.state
		r.state = StateOff
		r.eventHandler.OnStateChange(r.id, oldState, r.state)
		r.mu.Unlock()
		return
	}

	// Wait for boot delay
	if r.bootDelay > 0 {
		time.Sleep(r.bootDelay)
	}

	// Transition to ON
	r.mu.Lock()
	oldState := r.state
	r.state = StateOn
	r.eventHandler.OnStateChange(r.id, oldState, r.state)
	bootDuration := time.Since(r.bootStartTime)
	r.mu.Unlock()

	r.logger.Debug("Relay %s is now ON (locks: %d)", r.id, r.getLockCount())
	r.eventHandler.OnBootComplete(r.id, bootDuration)
}

// delayedShutdown waits for powerOffDelay then turns off the relay.
func (r *Relay) delayedShutdown(stopCh chan struct{}) {
	timer := time.NewTimer(r.powerOffDelay)
	defer timer.Stop()

	select {
	case <-timer.C:
		// Time to shut down
		r.mu.Lock()
		if len(r.locks) == 0 && r.state == StateOn {
			r.logger.Debug("Relay %s turning OFF (powerOffDelay elapsed)", r.id)

			// Call hardware turn off
			if err := r.hardwareTurnOff(); err != nil {
				r.logger.Error("Hardware error turning off %s: %v", r.id, err)
			}

			oldState := r.state
			r.state = StateCoolingDown
			r.lastTurnedOff = time.Now()
			r.eventHandler.OnStateChange(r.id, oldState, r.state)
			r.eventHandler.OnShutdownComplete(r.id)
		}

		// Get pending releases before clearing
		pendingReleases := make([]string, len(r.pendingDepReleases))
		copy(pendingReleases, r.pendingDepReleases)
		r.pendingDepReleases = nil
		r.shutdownStopCh = nil
		r.mu.Unlock()

		// NOW release dependencies - only after actual shutdown
		for _, lockID := range pendingReleases {
			for _, dep := range r.dependencies {
				dep.TurnOff(lockID)
			}
		}

	case <-stopCh:
		// Shutdown cancelled - relay was turned on again
		r.mu.Lock()
		r.logger.Debug("Relay %s shutdown cancelled (turned on again)", r.id)
		// Clear pending releases - dependencies are still needed
		r.pendingDepReleases = nil
		r.mu.Unlock()
	}
}

// getLockCount returns the current number of locks.
func (r *Relay) getLockCount() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.locks)
}

// GetState returns the current state of the relay.
func (r *Relay) GetState() RelayState {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.state
}

// GetID returns the relay ID.
func (r *Relay) GetID() string {
	return r.id
}
