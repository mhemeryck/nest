package config

import (
	"errors"
	"fmt"

	"github.com/mhemeryck/nest/internal/entity"
)

func projectLocks(unitID string, locks []UnitLockConfig) ([]LockConfig, error) {
	var projected []LockConfig
	var errs error
	for i, lock := range locks {
		relay, err := projectEndpointRef(fmt.Sprintf("entities.locks[%d].actuator", i), lock.Actuator, endpointActorSysfs, endpointKindSysfsRelay)
		errs = errors.Join(errs, err)
		projected = append(projected, LockConfig{ID: string(entity.NewID(unitID, entity.TypeLock, lock.ID)), Name: lock.Name, Relay: relay, Pulse: lock.Pulse})
	}
	return projected, errs
}

func validateLocks(root *Root, knownRelays map[string]struct{}) error {
	var errs error
	var ids []string
	for i, lock := range root.Locks {
		field := fmt.Sprintf("locks[%d]", i)
		errs = errors.Join(errs, validateEntityID(field+".id", lock.ID, entity.TypeLock), validateRequiredField(field+".name", lock.Name), validateRelayReference(field+".relay", lock.Relay, knownRelays))
		if lock.Pulse <= 0 {
			errs = errors.Join(errs, fmt.Errorf("%s.pulse: must be positive", field))
		}
		ids = append(ids, lock.ID)
	}
	devices := make(map[string]string)
	for _, relay := range root.Relays {
		devices[relay.ID] = relay.Device
	}
	owners := make(map[string]bool)
	for _, light := range root.Lights {
		owners[devices[light.Relay]] = true
	}
	for _, cover := range root.Covers {
		owners[devices[cover.OpenRelay]] = true
		owners[devices[cover.CloseRelay]] = true
	}
	for _, lock := range root.Locks {
		device := devices[lock.Relay]
		if device == "" {
			continue
		}
		if owners[device] {
			errs = errors.Join(errs, fmt.Errorf("lock %q: shared relay device %q", lock.ID, device))
		}
		owners[device] = true
	}
	return errors.Join(errs, validateUniqueValues("locks", "id", "id", ids))
}
