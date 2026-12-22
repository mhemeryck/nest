package sysfs

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestLockDeadlineWithBlockedObservations(t *testing.T) {
	relay, _ := outputPairFixture(t, Off, Off)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	commands := make(chan Command)
	result := make(chan error, 1)
	go func() {
		result <- Run(ctx, []*Device{relay}, commands, make(chan StateChange), make(chan struct{}), Options{Locks: []LockConfig{{ID: "edison.lock.front", DeviceID: relay.Identifier, Pulse: 100 * time.Millisecond}}})
	}()
	commands <- Command{Kind: LockCommand, LockID: "edison.lock.front"}
	require.Eventually(t, func() bool { value, err := readValue(relay.Path); return err == nil && value == On }, time.Second, time.Millisecond)
	require.Eventually(t, func() bool { value, err := readValue(relay.Path); return err == nil && value == Off }, time.Second, time.Millisecond)
	cancel()
	require.NoError(t, <-result)
}

func TestPrepareLocksRejectsInvalidConfigs(t *testing.T) {
	relay, _ := outputPairFixture(t, Off, Off)
	valid := LockConfig{ID: "edison.lock.front", DeviceID: relay.Identifier, Pulse: time.Second}
	for _, configs := range [][]LockConfig{
		{{ID: "", DeviceID: relay.Identifier, Pulse: time.Second}},
		{{ID: valid.ID, DeviceID: "missing", Pulse: time.Second}},
		{{ID: valid.ID, DeviceID: relay.Identifier, Pulse: 0}},
		{valid, valid},
		{valid, {ID: "edison.lock.other", DeviceID: relay.Identifier, Pulse: time.Second}},
	} {
		_, _, err := prepareLocks([]*Device{relay}, configs)
		require.Error(t, err)
	}
}

func TestLockRejectsDirectRelayCommand(t *testing.T) {
	relay, _ := outputPairFixture(t, Off, Off)
	commands := make(chan Command, 1)
	commands <- Command{Kind: OnCommand, DeviceID: relay.Identifier}
	err := Run(t.Context(), []*Device{relay}, commands, make(chan StateChange), make(chan struct{}), Options{Locks: []LockConfig{{ID: "edison.lock.front", DeviceID: relay.Identifier, Pulse: time.Second}}})
	require.ErrorContains(t, err, "direct command to lock-owned output")
	assertOutput(t, relay, Off)
}
