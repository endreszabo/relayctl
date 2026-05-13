package relay

// Controller interface for relay control operations.
//
// Controller is designed for centralized management of multiple relays.
// It's optional - pass nil if you don't need centralized control.
//
// Implement this interface if you want to:
// - Manage a collection of relays from a single point
// - Add authentication/authorization checks
// - Log all relay operations centrally
// - Implement custom relay lookup logic
type Controller interface {
	// TurnOn turns on a relay by ID with a lock identifier.
	// The lock ID is used to track which "user" or process requested the relay.
	TurnOn(relayID string, lockID string) error

	// TurnOff turns off a relay by ID, releasing a lock identifier.
	TurnOff(relayID string, lockID string) error
}

// NoOpController is a Controller that does nothing.
// Use this when you need a Controller interface but don't require any functionality.
type NoOpController struct{}

// TurnOn is a no-op implementation.
func (c *NoOpController) TurnOn(relayID string, lockID string) error {
	return nil
}

// TurnOff is a no-op implementation.
func (c *NoOpController) TurnOff(relayID string, lockID string) error {
	return nil
}
