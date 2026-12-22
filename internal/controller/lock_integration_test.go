package controller

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mhemeryck/nest/internal/entity"
	"github.com/mhemeryck/nest/internal/mqtt"
	"github.com/mhemeryck/nest/internal/registry"
	"github.com/mhemeryck/nest/internal/sysfs"
	"github.com/stretchr/testify/require"
)

func TestUnlockThroughMQTTAndSysfs(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	path := filepath.Join(t.TempDir(), "ro_value")
	require.NoError(t, os.WriteFile(path, []byte("1\n"), 0600))
	const id entity.LockID = "edison.lock.front"
	const pulse = 250 * time.Millisecond
	reg := registry.Build(&entity.Root{Locks: []entity.Lock{{ID: id, Name: "Front door", Pulse: pulse}}})
	commands := make(chan sysfs.Command)
	states := make(chan sysfs.StateChange)
	mqttEvents := make(chan mqtt.Event)
	mqttCommands := make(chan mqtt.Command, 16)
	controllerDone := make(chan struct{})
	sysfsDone := make(chan struct{})
	result := make(chan error, 1)
	go Run(ctx, reg, commands, mqttCommands, nil, mqtt.NewTopics("nest", "edison"), states, mqttEvents, nil, controllerDone)
	go func() {
		result <- sysfs.Run(ctx, []*sysfs.Device{{Identifier: "relay", Path: path, Type: sysfs.RelayOutput}}, commands, states, sysfsDone, sysfs.Options{Locks: []sysfs.LockConfig{{ID: id, DeviceID: "relay", Pulse: pulse}}})
	}()
	expectState := func(want string) {
		t.Helper()
		select {
		case cmd := <-mqttCommands:
			require.Equal(t, "nest/units/edison/locks/front/state", cmd.Publish.Topic)
			require.Equal(t, want, string(cmd.Publish.Payload))
		case <-time.After(2 * time.Second):
			t.Fatal("missing lock state")
		}
	}
	unlock := func() {
		mqttEvents <- mqtt.ReceivedEvent(mqtt.ReceivedMessage{Topic: "nest/units/edison/locks/front/command", Payload: []byte("UNLOCK")})
	}
	expectState("ready")
	unlock()
	expectState("releasing")
	value, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "1\n", string(value))
	expectState("ready")
	value, err = os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "0\n", string(value))
	unlock()
	expectState("releasing")
	cancel()
	require.NoError(t, <-result)
	<-controllerDone
	value, err = os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "0\n", string(value))
}
