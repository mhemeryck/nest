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
