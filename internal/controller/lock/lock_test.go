package lock

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestReleaseCycle(t *testing.T) {
	start := time.Unix(100, 0)
	const pulse = 500 * time.Millisecond
	first := State{Deadline: start.Add(pulse)}
	second := State{Deadline: start.Add(3 * pulse)}
	var state State
	for _, step := range []struct {
		elapsed time.Duration
		input   Input
		want    Result
	}{
		{0, CheckDeadline, Result{}},
		{0, Unlock, Result{first, RelayOn}},
		{pulse / 2, Unlock, Result{State: first}},
		{pulse - time.Nanosecond, CheckDeadline, Result{State: first}},
		{pulse, CheckDeadline, Result{Effect: RelayOff}},
		{2 * pulse, Unlock, Result{second, RelayOn}},
		{2 * pulse, CheckDeadline, Result{State: second}},
		{4 * pulse, CheckDeadline, Result{Effect: RelayOff}},
		{4 * pulse, CheckDeadline, Result{}},
	} {
		got, err := Transition(state, step.input, start.Add(step.elapsed), pulse)
		require.NoError(t, err)
		require.Equal(t, step.want, got, "at %s, input %d", step.elapsed, step.input)
		state = got.State
	}
}

func TestExpiryTakesPriority(t *testing.T) {
	deadline := time.Unix(100, 0)
	for _, input := range []Input{Unlock, CheckDeadline, 0} {
		got, err := Transition(State{Deadline: deadline}, input, deadline, 0)
		require.NoError(t, err)
		assert.Equal(t, Result{Effect: RelayOff}, got)
	}
}

func TestInvalidRequests(t *testing.T) {
	now := time.Unix(100, 0)
	for _, tc := range []struct {
		state State
		input Input
		at    time.Time
		pulse time.Duration
	}{
		{State{}, Unlock, now, 0},
		{State{}, Unlock, now, -time.Second},
		{State{}, Unlock, time.Time{}, time.Second},
		{State{Deadline: now.Add(time.Second)}, 0, now, time.Second},
	} {
		got, err := Transition(tc.state, tc.input, tc.at, tc.pulse)
		require.Error(t, err)
		assert.Equal(t, Result{State: tc.state}, got)
	}
}
