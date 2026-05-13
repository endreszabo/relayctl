// Package relay provides an intelligent relay control system for managing
// power states of hardware devices with optimized boot/shutdown sequences.
//
// The system handles complex dependencies between devices and optimizes the
// timing of when each device should turn on/off to minimize total startup time
// while respecting hardware constraints.
package relay

// RelayState represents the current state of a relay.
type RelayState int

const (
	// StateOff indicates the relay is powered off.
	StateOff RelayState = iota

	// StateCoolingDown indicates the relay recently turned off and is in cooldown period.
	StateCoolingDown

	// StateBooting indicates the relay is currently booting up.
	StateBooting

	// StateOn indicates the relay is fully operational.
	StateOn
)

// String returns the string representation of the relay state.
func (s RelayState) String() string {
	switch s {
	case StateOff:
		return "OFF"
	case StateCoolingDown:
		return "COOLING_DOWN"
	case StateBooting:
		return "BOOTING"
	case StateOn:
		return "ON"
	default:
		return "UNKNOWN"
	}
}
