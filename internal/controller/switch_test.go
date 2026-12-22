package controller

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mhemeryck/nest/internal/config"
	"github.com/mhemeryck/nest/internal/controller/event"
	"github.com/mhemeryck/nest/internal/entity"
	"github.com/mhemeryck/nest/internal/mqtt"
	"github.com/mhemeryck/nest/internal/registry"
	"github.com/mhemeryck/nest/internal/sysfs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemoteSwitch(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "test", "fixtures", "config.local-mqtt.yaml"))
	require.NoError(t, err)
	fixture := strings.Replace(string(data), "lights:\n        - id: remote_light", "switches:\n        - id: socket", 1)
	fixture = strings.ReplaceAll(fixture, "remote.light.remote_light", "remote.switch.socket")
	path := filepath.Join(t.TempDir(), "switch.yaml")
	require.NoError(t, os.WriteFile(path, []byte(fixture), 0600))
	local, err := config.Load(path, "local")
	require.NoError(t, err)
	require.Len(t, local.RemoteSourceBindings, 1)
	assert.Equal(t, "remote.switch.socket", local.RemoteSourceBindings[0].Target)
	remote, err := config.Load(path, "remote")
	require.NoError(t, err)
	index := registry.Build(config.ToEntityRoot(remote))
	button := event.PushButton{ButtonID: "local.button.office_button", Delivery: entity.ExecutionTransportModbus}
	pressed := eventsFromPushButton(index, button, event.PushButtonPressedKind)
	require.Len(t, pressed, 1)
	require.NotNil(t, pressed[0].Light)
	assert.Empty(t, eventsFromPushButton(index, button, event.PushButtonReleasedKind))
	commands := make(chan sysfs.Command, 1)
	dispatchLightEvent(t.Context(), index, commands, *pressed[0].Light)
	require.Len(t, commands, 1)
	assert.Equal(t, sysfs.Command{DeviceID: "ro_3_12", Kind: sysfs.ToggleCommand}, <-commands)

	topics := mqtt.NewTopics("nest", "remote")
	discovery := mqtt.BuildHomeAssistantDeviceDiscovery(registry.Lights(index), nil, topics)
	require.Len(t, discovery.Components, 1)
	component := discovery.Components["switch-socket"]
	assert.Equal(t, "switch", component.Platform)
	assert.Equal(t, "switch.remote_socket", component.DefaultEntityID)
	assert.Equal(t, "nest_remote_switch_socket", component.UniqueID)
	assert.Equal(t, "{{ value_json.state }}", component.ValueTemplate)
	assert.Empty(t, component.StateValueTemplate)
	assert.Equal(t, "nest/units/remote/switches/socket/command", component.CommandTopic)
	assert.Equal(t, "nest/units/remote/switches/socket/state", component.StateTopic)
	state, err := mqtt.LightStateMessage(topics, mqtt.LightObservation{LightID: pressed[0].Light.LightID, State: "ON"})
	require.NoError(t, err)
	assert.Equal(t, component.StateTopic, state.Topic)
	for payload, want := range map[string]sysfs.CommandKind{"ON": sysfs.OnCommand, "OFF": sysfs.OffCommand} {
		command, ok := semanticEventFromMQTTMessage(index, topics, mqtt.ReceivedMessage{Topic: component.CommandTopic, Payload: []byte(payload)})
		require.True(t, ok)
		require.NotNil(t, command.Light)
		dispatchLightEvent(t.Context(), index, commands, *command.Light)
		require.Len(t, commands, 1)
		assert.Equal(t, sysfs.Command{DeviceID: "ro_3_12", Kind: want}, <-commands)
	}
	_, ok := semanticEventFromMQTTMessage(index, topics, mqtt.ReceivedMessage{Topic: "nest/units/remote/lights/socket/command", Payload: []byte("ON")})
	assert.False(t, ok)
}
