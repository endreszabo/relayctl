package relay

import "testing"

func TestRelayStateString(t *testing.T) {
	tests := []struct {
		state    RelayState
		expected string
	}{
		{StateOff, "OFF"},
		{StateCoolingDown, "COOLING_DOWN"},
		{StateBooting, "BOOTING"},
		{StateOn, "ON"},
		{RelayState(99), "UNKNOWN"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			if got := tt.state.String(); got != tt.expected {
				t.Errorf("RelayState.String() = %v, want %v", got, tt.expected)
			}
		})
	}
}
