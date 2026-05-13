package relay

import "time"

// Option is a function that configures a Relay.
// Use the With* functions to create options for NewRelay.
type Option func(*Relay)

// WithBootDelay sets the time required for the relay to boot.
// Defaults to 0 if not specified.
func WithBootDelay(d time.Duration) Option {
	return func(r *Relay) {
		r.bootDelay = d
	}
}

// WithCooldownPeriod sets the minimum time to wait after turning off before
// turning on again. This protects hardware from rapid cycling.
// Defaults to 0 if not specified.
func WithCooldownPeriod(d time.Duration) Option {
	return func(r *Relay) {
		r.cooldownPeriod = d
	}
}

// WithPowerOffDelay sets the delay to wait before actually powering off
// after the last lock is released. This allows for graceful shutdown
// and prevents rapid on/off cycling.
// Defaults to 0 if not specified.
func WithPowerOffDelay(d time.Duration) Option {
	return func(r *Relay) {
		r.powerOffDelay = d
	}
}

// WithHardwareControl sets the hardware functions for turning the relay on and off.
// Both functions should return nil on success, or an error if the hardware operation fails.
//
// Example:
//
//	hwOn := func() error { return myHardware.TurnOn(); }
//	hwOff := func() error { return myHardware.TurnOff(); }
//	relay.NewRelay("id", ctrl, relay.WithHardwareControl(hwOn, hwOff))
func WithHardwareControl(turnOn, turnOff func() error) Option {
	return func(r *Relay) {
		r.hardwareTurnOn = turnOn
		r.hardwareTurnOff = turnOff
	}
}

// WithDependencies sets the relay dependencies.
// When this relay turns on, all dependencies will be turned on first with
// optimized timing to minimize total boot time.
// Dependencies are turned off after this relay's shutdown completes.
func WithDependencies(relays ...*Relay) Option {
	return func(r *Relay) {
		r.dependencies = relays
	}
}

// WithLogger sets the logger for the relay.
// If not specified, defaults to NoOpLogger (silent operation).
//
// Example:
//
//	logger := &MyLogger{} // implements relay.Logger
//	relay.NewRelay("id", ctrl, relay.WithLogger(logger))
func WithLogger(logger Logger) Option {
	return func(r *Relay) {
		r.logger = logger
	}
}

// WithEventHandler sets the event handler for the relay.
// If not specified, defaults to NoOpEventHandler (no events).
//
// Example:
//
//	handler := &MyEventHandler{} // implements relay.EventHandler
//	relay.NewRelay("id", ctrl, relay.WithEventHandler(handler))
func WithEventHandler(handler EventHandler) Option {
	return func(r *Relay) {
		r.eventHandler = handler
	}
}

// WithController sets the controller for the relay.
// The controller is optional and can be used for centralized relay management.
// Most users can pass nil for this parameter.
func WithController(controller Controller) Option {
	return func(r *Relay) {
		r.controller = controller
	}
}
