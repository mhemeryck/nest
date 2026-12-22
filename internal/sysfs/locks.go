package sysfs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/mhemeryck/nest/internal/controller/lock"
	"github.com/mhemeryck/nest/internal/entity"
)

type LockConfig struct {
	ID       entity.LockID
	DeviceID string
	Pulse    time.Duration
}

type LockState struct {
	ID        entity.LockID
	Releasing bool
}

type localLock struct {
	config LockConfig
	device *Device
	state  lock.State
}

func prepareLocks(devices []*Device, configs []LockConfig) ([]localLock, []*Device, error) {
	byID := make(map[string]*Device)
	for _, device := range devices {
		byID[device.Identifier] = device
	}
	owned := make(map[string]bool)
	ids := make(map[entity.LockID]bool)
	var locks []localLock
	for _, cfg := range configs {
		device := byID[cfg.DeviceID]
		if cfg.ID == "" || ids[cfg.ID] || cfg.Pulse <= 0 || device == nil || device.Type != RelayOutput || owned[device.Path] {
			return nil, nil, fmt.Errorf("invalid lock configuration %q", cfg.ID)
		}
		ids[cfg.ID] = true
		owned[device.Path] = true
		locks = append(locks, localLock{config: cfg, device: device})
	}
	var remaining []*Device
	for _, device := range devices {
		if !owned[device.Path] {
			remaining = append(remaining, device)
		}
	}
	return locks, remaining, nil
}

func lockOwnsDevice(locks []localLock, id string) bool {
	for _, l := range locks {
		if l.device.Identifier == id {
			return true
		}
	}
	return false
}

func stopLocks(locks []localLock) error {
	var errs error
	for _, l := range locks {
		errs = errors.Join(errs, writeAndConfirmOutput(l.device, Off))
	}
	return errs
}

func runLocks(ctx context.Context, locks []localLock, commands <-chan entity.LockID, states chan<- StateChange) (err error) {
	defer func() { err = errors.Join(err, stopLocks(locks)) }()
	if err := stopLocks(locks); err != nil {
		return err
	}
	pending := make(map[entity.LockID]LockState)
	for _, l := range locks {
		pending[l.config.ID] = LockState{ID: l.config.ID}
	}
	timer := time.NewTimer(time.Hour)
	defer timer.Stop()
	for {
		if ctx.Err() != nil {
			return nil
		}
		var next time.Time
		for i := range locks {
			l := &locks[i]
			if err := advanceLock(l, lock.CheckDeadline, pending); err != nil {
				return err
			}
			if deadline := l.state.Deadline; !deadline.IsZero() && (next.IsZero() || deadline.Before(next)) {
				next = deadline
			}
		}
		var deadline <-chan time.Time
		if !next.IsZero() {
			timer.Reset(time.Until(next))
			deadline = timer.C
		} else {
			timer.Stop()
		}
		var publish chan<- StateChange
		var snapshot LockState
		for _, l := range locks {
			if state, ok := pending[l.config.ID]; ok {
				snapshot = state
				publish = states
				break
			}
		}
		select {
		case <-ctx.Done():
			return nil
		case <-deadline:
		case publish <- StateChange{Lock: &snapshot}:
			delete(pending, snapshot.ID)
		case id, ok := <-commands:
			if !ok {
				return nil
			}
			l := findLocalLock(locks, id)
			if l == nil {
				return fmt.Errorf("unknown local lock %q", id)
			}
			if ctx.Err() != nil {
				return nil
			}
			if err := advanceLock(l, lock.Unlock, pending); err != nil {
				return err
			}
		}
	}
}

func findLocalLock(locks []localLock, id entity.LockID) *localLock {
	for i := range locks {
		if locks[i].config.ID == id {
			return &locks[i]
		}
	}
	return nil
}

func advanceLock(l *localLock, input lock.Input, pending map[entity.LockID]LockState) error {
	result, err := lock.Transition(l.state, input, time.Now(), l.config.Pulse)
	if err != nil {
		return err
	}
	switch result.Effect {
	case lock.NoEffect:
		return nil
	case lock.RelayOn:
		// Confirm the relay is off before starting a new release pulse.
		if err := writeAndConfirmOutput(l.device, Off); err != nil {
			return err
		}
		if err := writeAndConfirmOutput(l.device, On); err != nil {
			return err
		}
	case lock.RelayOff:
		if err := writeAndConfirmOutput(l.device, Off); err != nil {
			return err
		}
	}
	l.state = result.State
	pending[l.config.ID] = LockState{ID: l.config.ID, Releasing: !l.state.Deadline.IsZero()}
	return nil
}
