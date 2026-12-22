package config

import (
	"testing"
	"time"

	"github.com/mhemeryck/nest/internal/entity"
	"github.com/stretchr/testify/require"
)

func TestProjectLock(t *testing.T) {
	global := coverFixture(t)
	unit := global.Units["controller_1"]
	unit.Actors.Sysfs.Relays = append(unit.Actors.Sysfs.Relays, RelayConfig{ID: "strike", Name: "Strike", Device: "ro_3_11"})
	unit.Entities.Locks = []UnitLockConfig{{ID: "front", Name: "Front door", Pulse: time.Second, Actuator: EndpointRefConfig{Actor: "sysfs", Kind: "relay", ID: "strike"}}}
	global.Units["controller_1"] = unit
	root, err := ProjectUnit(global, "controller_1")
	require.NoError(t, err)
	require.NoError(t, Validate(root))
	require.Equal(t, []entity.Lock{{ID: "controller_1.lock.front", Name: "Front door", Relay: "strike", Pulse: time.Second}}, ToEntityRoot(root).Locks)
	other, err := ProjectUnit(global, "controller_2")
	require.NoError(t, err)
	require.Empty(t, other.Locks)
}

func TestValidateLocks(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Root)
		want   string
	}{
		{"zero pulse", func(root *Root) { root.Locks[0].Pulse = 0 }, "pulse: must be positive"},
		{"negative pulse", func(root *Root) { root.Locks[0].Pulse = -time.Second }, "pulse: must be positive"},
		{"duplicate ID", func(root *Root) { root.Locks = append(root.Locks, root.Locks[0]) }, "duplicate id"},
		{"unknown relay", func(root *Root) { root.Locks[0].Relay = "missing" }, "unknown relay"},
		{"shared light", func(root *Root) { root.Locks[0].Relay = root.Lights[0].Relay }, "shared relay device"},
		{"shared cover", func(root *Root) { root.Locks[0].Relay = root.Covers[0].OpenRelay }, "shared relay device"},
		{"shared lock", func(root *Root) {
			other := root.Locks[0]
			other.ID = "controller_1.lock.other"
			root.Locks = append(root.Locks, other)
		}, "shared relay device"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, err := ProjectUnit(coverFixture(t), "controller_1")
			require.NoError(t, err)
			root.Relays = append(root.Relays, RelayConfig{ID: "strike", Name: "Strike", Device: "ro_3_11"})
			root.Locks = []LockConfig{{ID: "controller_1.lock.front", Name: "Front door", Relay: "strike", Pulse: time.Second}}
			require.NoError(t, Validate(root))
			tt.mutate(root)
			require.ErrorContains(t, Validate(root), tt.want)
		})
	}
}
