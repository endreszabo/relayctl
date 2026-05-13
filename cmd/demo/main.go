// Demo application for the relay control system.
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/endreszabo/relayctl/relay"
)

// ConsoleLogger is a simple logger that prints to stdout.
type ConsoleLogger struct{}

func (l *ConsoleLogger) Debug(msg string, args ...any) {
	fmt.Printf("[DEBUG] "+msg+"\n", args...)
}

func (l *ConsoleLogger) Info(msg string, args ...any) {
	fmt.Printf("[INFO] "+msg+"\n", args...)
}

func (l *ConsoleLogger) Error(msg string, args ...any) {
	fmt.Printf("[ERROR] "+msg+"\n", args...)
}

// DemoEventHandler prints events with emojis for visual feedback.
type DemoEventHandler struct{}

func (h *DemoEventHandler) OnStateChange(relayID string, oldState, newState relay.RelayState) {
	// Don't log every state change to reduce noise
}

func (h *DemoEventHandler) OnBootStart(relayID string, bootDelay time.Duration) {
	fmt.Printf("🔄 Relay %s turning ON (bootDelay: %v)...\n", relayID, bootDelay)
}

func (h *DemoEventHandler) OnBootComplete(relayID string, duration time.Duration) {
	fmt.Printf("✓ Relay %s is now ON\n", relayID)
}

func (h *DemoEventHandler) OnShutdownScheduled(relayID string, delay time.Duration) {
	fmt.Printf("⏲️  Relay %s scheduled for shutdown in %v\n", relayID, delay)
}

func (h *DemoEventHandler) OnShutdownComplete(relayID string) {
	fmt.Printf("🔴 Relay %s turning OFF\n", relayID)
}

func (h *DemoEventHandler) OnDependencyStart(relayID, depID string, delay time.Duration) {
	// Handled in the main TurnOn logic
}

func (h *DemoEventHandler) OnLockAdded(relayID, lockID string) {
	// Quiet, too noisy
}

func (h *DemoEventHandler) OnLockRemoved(relayID, lockID string, remainingLocks int) {
	fmt.Printf("🔽 Relay %s lock removed, remaining locks: %d\n", relayID, remainingLocks)
}

func main() {
	// Mock hardware functions for demo
	mockTurnOn := func(id string) func() error {
		return func() error {
			fmt.Printf("  [HW] Sending command to turn ON %s\n", id)
			return nil
		}
	}
	mockTurnOff := func(id string) func() error {
		return func() error {
			fmt.Printf("  [HW] Sending command to turn OFF %s\n", id)
			return nil
		}
	}

	logger := &ConsoleLogger{}
	eventHandler := &DemoEventHandler{}

	// Create relays with simplified dependencies

	// Network switch: 30s to fully boot
	networkSwitch := relay.NewRelay("network_switch", nil,
		relay.WithBootDelay(30*time.Second),
		relay.WithCooldownPeriod(2*time.Second),
		relay.WithPowerOffDelay(5*time.Second),
		relay.WithHardwareControl(mockTurnOn("network_switch"), mockTurnOff("network_switch")),
		relay.WithLogger(logger),
		relay.WithEventHandler(eventHandler),
	)

	// Projector: 15s to fully boot
	projector := relay.NewRelay("projector", nil,
		relay.WithBootDelay(15*time.Second),
		relay.WithCooldownPeriod(10*time.Second),
		relay.WithPowerOffDelay(3*time.Second),
		relay.WithHardwareControl(mockTurnOn("projector"), mockTurnOff("projector")),
		relay.WithLogger(logger),
		relay.WithEventHandler(eventHandler),
	)

	// Computer: needs network, takes 25s to boot
	// Optimization: Starts at T=5s (30s - 25s), both ready at T=30s
	relay.NewRelay("computer", nil,
		relay.WithBootDelay(25*time.Second),
		relay.WithCooldownPeriod(1*time.Second),
		relay.WithPowerOffDelay(2*time.Second),
		relay.WithHardwareControl(mockTurnOn("computer"), mockTurnOff("computer")),
		relay.WithDependencies(networkSwitch),
		relay.WithLogger(logger),
		relay.WithEventHandler(eventHandler),
	)

	// Vision mixer: needs network, takes 8s to boot
	// Optimization: Starts at T=22s (30s - 8s), ready at T=30s
	visionMixer := relay.NewRelay("vision_mixer", nil,
		relay.WithBootDelay(8*time.Second),
		relay.WithCooldownPeriod(2*time.Second),
		relay.WithPowerOffDelay(2*time.Second),
		relay.WithHardwareControl(mockTurnOn("vision_mixer"), mockTurnOff("vision_mixer")),
		relay.WithDependencies(networkSwitch),
		relay.WithLogger(logger),
		relay.WithEventHandler(eventHandler),
	)

	// Video matrix: needs projector and vision mixer
	videoMatrix := relay.NewRelay("video_matrix", nil,
		relay.WithBootDelay(5*time.Second),
		relay.WithCooldownPeriod(1*time.Second),
		relay.WithPowerOffDelay(1*time.Second),
		relay.WithHardwareControl(mockTurnOn("video_matrix"), mockTurnOff("video_matrix")),
		relay.WithDependencies(projector, visionMixer),
		relay.WithLogger(logger),
		relay.WithEventHandler(eventHandler),
	)

	ctx := context.Background()

	// Example 1: Turn on video matrix with optimized timing
	fmt.Println("=== Example 1: Optimized parallel boot sequence ===")
	fmt.Println("Expected timing:")
	fmt.Println("  T=0s:  Network switch & Projector start")
	fmt.Println("  T=5s:  Computer starts (network needs 30s, computer needs 25s)")
	fmt.Println("  T=10s: Video matrix can start (projector done at 15s, mixer at 30s)")
	fmt.Println("  T=22s: Vision mixer starts (network needs 30s, mixer needs 8s)")
	fmt.Println("  T=30s: Everything ready!")
	fmt.Println()

	startTime := time.Now()
	if err := videoMatrix.TurnOn(ctx, "user1"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	elapsed := time.Since(startTime)
	fmt.Printf("\n✓ Video matrix ready in %v\n", elapsed.Round(time.Second))
	fmt.Println()

	time.Sleep(2 * time.Second)

	// Example 2: Turn off
	fmt.Println("=== Example 2: Shutting down ===")
	videoMatrix.TurnOff("user1")
	fmt.Println()

	time.Sleep(5 * time.Second)

	// Example 3: Sound mixer scenario
	fmt.Println("=== Example 3: Sound mixer scenario ===")

	slowSwitch := relay.NewRelay("slow_network_switch", nil,
		relay.WithBootDelay(5*time.Minute),
		relay.WithCooldownPeriod(5*time.Second),
		relay.WithPowerOffDelay(10*time.Second),
		relay.WithHardwareControl(mockTurnOn("slow_network_switch"), mockTurnOff("slow_network_switch")),
		relay.WithLogger(logger),
		relay.WithEventHandler(eventHandler),
	)

	soundMixer := relay.NewRelay("sound_mixer", nil,
		relay.WithBootDelay(30*time.Second),
		relay.WithCooldownPeriod(3*time.Second),
		relay.WithPowerOffDelay(5*time.Second),
		relay.WithHardwareControl(mockTurnOn("sound_mixer"), mockTurnOff("sound_mixer")),
		relay.WithDependencies(slowSwitch),
		relay.WithLogger(logger),
		relay.WithEventHandler(eventHandler),
	)

	fmt.Println("Switch takes 5 minutes, sound mixer takes 30 seconds")
	fmt.Println("Expected: Mixer starts at T=4:30, both ready at T=5:00")
	fmt.Println()

	startTime = time.Now()
	if err := soundMixer.TurnOn(ctx, "user1"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	elapsed = time.Since(startTime)
	fmt.Printf("\n✓ Sound mixer ready in %v\n", elapsed.Round(time.Second))

	// Example 4: Mid-boot optimization
	fmt.Println("\n=== Example 4: Mid-boot optimization ===")

	slowSwitch2 := relay.NewRelay("slow_network_switch_2", nil,
		relay.WithBootDelay(5*time.Minute),
		relay.WithCooldownPeriod(5*time.Second),
		relay.WithPowerOffDelay(10*time.Second),
		relay.WithHardwareControl(mockTurnOn("slow_network_switch_2"), mockTurnOff("slow_network_switch_2")),
		relay.WithLogger(logger),
		relay.WithEventHandler(eventHandler),
	)

	device1 := relay.NewRelay("device1", nil,
		relay.WithBootDelay(1*time.Minute),
		relay.WithCooldownPeriod(3*time.Second),
		relay.WithPowerOffDelay(5*time.Second),
		relay.WithHardwareControl(mockTurnOn("device1"), mockTurnOff("device1")),
		relay.WithDependencies(slowSwitch2),
		relay.WithLogger(logger),
		relay.WithEventHandler(eventHandler),
	)

	mixer2 := relay.NewRelay("mixer2", nil,
		relay.WithBootDelay(30*time.Second),
		relay.WithCooldownPeriod(3*time.Second),
		relay.WithPowerOffDelay(5*time.Second),
		relay.WithHardwareControl(mockTurnOn("mixer2"), mockTurnOff("mixer2")),
		relay.WithDependencies(slowSwitch2),
		relay.WithLogger(logger),
		relay.WithEventHandler(eventHandler),
	)

	fmt.Println("Scenario: device1 starts (kicks off 5min switch boot)")
	fmt.Println("After 2 minutes, mixer2 wants to start")
	fmt.Println("Switch has 3min remaining, mixer needs 30s")
	fmt.Println("Expected: mixer waits 2:30 (not 4:30!)")
	fmt.Println()

	// Start device1 in background
	go func() {
		device1.TurnOn(ctx, "user1")
	}()

	fmt.Println("Waiting 2 minutes while switch boots...")
	time.Sleep(2 * time.Minute)

	fmt.Println("\nNow turning on mixer2...")
	startTime = time.Now()
	if err := mixer2.TurnOn(ctx, "user2"); err != nil {
		fmt.Printf("Error: %v\n", err)
	}
	elapsed = time.Since(startTime)
	fmt.Printf("\n✓ Mixer2 ready in %v (optimized based on remaining switch boot time)\n", elapsed.Round(time.Second))

	fmt.Println("\n=== Demo complete ===")
}
