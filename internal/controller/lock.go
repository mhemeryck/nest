package controller

import (
	"bytes"
	"context"
	"log/slog"

	"github.com/mhemeryck/nest/internal/controller/event"
	"github.com/mhemeryck/nest/internal/entity"
	"github.com/mhemeryck/nest/internal/mqtt"
	"github.com/mhemeryck/nest/internal/registry"
	"github.com/mhemeryck/nest/internal/sysfs"
)

func dispatchLockEvent(ctx context.Context, index *registry.Registry, commands chan<- sysfs.Command, lockID entity.LockID) {
	if _, ok := registry.LockByID(index, lockID); !ok {
		slog.Error("unknown lock", "lock_id", lockID)
		return
	}
	select {
	case <-ctx.Done():
	case commands <- sysfs.Command{Kind: sysfs.LockCommand, LockID: lockID}:
	}
}

func semanticLockEventFromMQTTMessage(index *registry.Registry, lockID entity.LockID, payload []byte) (event.Event, bool) {
	if _, ok := registry.LockByID(index, lockID); !ok {
		slog.Warn("mqtt command references unknown lock", "lock_id", lockID)
		return event.Event{}, false
	}
	if string(bytes.TrimSpace(payload)) != mqtt.LockCommandUnlock {
		slog.Warn("invalid mqtt lock command payload", "lock_id", lockID)
		return event.Event{}, false
	}
	return event.Event{Kind: event.LockKind, LockID: lockID}, true
}
