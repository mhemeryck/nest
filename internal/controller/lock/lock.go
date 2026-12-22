// Package lock models a momentary release relay independently of door position.
// The door re-latches mechanically. Neither relay state confirms a secure door.
package lock

import (
	"fmt"
	"time"
)

type Input uint8

const (
	Unlock Input = iota + 1
	CheckDeadline
)

type Effect uint8

const (
	NoEffect Effect = iota
	RelayOn
	RelayOff
)

// State is ready at zero and releasing while a deadline is set.
type State struct {
	Deadline time.Time
}

type Result struct {
	State  State
	Effect Effect
}

// Transition consumes an unlock request or timer notification.
// The caller schedules the deadline and must apply RelayOff successfully
// before accepting another unlock. Expiry consumes any coincident request.
func Transition(state State, input Input, now time.Time, pulse time.Duration) (Result, error) {
	unchanged := Result{State: state}
	if now.IsZero() {
		return unchanged, fmt.Errorf("lock transition requires a nonzero time")
	}
	if !state.Deadline.IsZero() && !now.Before(state.Deadline) {
		return Result{Effect: RelayOff}, nil
	}
	switch input {
	case CheckDeadline:
		return unchanged, nil
	case Unlock:
		if !state.Deadline.IsZero() {
			return unchanged, nil
		}
		if pulse <= 0 {
			return unchanged, fmt.Errorf("lock pulse duration must be positive")
		}
		return Result{State: State{Deadline: now.Add(pulse)}, Effect: RelayOn}, nil
	default:
		return unchanged, fmt.Errorf("invalid lock input: %d", input)
	}
}
