package controller

import (
	"context"
	"log/slog"

	"github.com/mhemeryck/nest/internal/controller/event"
	"github.com/mhemeryck/nest/internal/entity"
	"github.com/mhemeryck/nest/internal/registry"
	"github.com/mhemeryck/nest/internal/sysfs"
)

func handleLightToggle(ctx context.Context, index *registry.Registry, sysfsCommands chan<- sysfs.Command, lightEvent event.Light) {
	light, ok := registry.LightByID(index, lightEvent.LightID)
	if !ok {
		slog.Error("unknown relay output", "output_id", lightEvent.LightID)
		return
	}

	cmd, ok := relayToggleCommandForLight(index, light)
	if !ok {
		return
	}

	select {
	case <-ctx.Done():
		return
	case sysfsCommands <- cmd:
	}

	slog.Info(
		string(entity.OutputType(string(lightEvent.LightID)))+" toggled",
		"output_id",
		lightEvent.LightID,
		"name",
		lightEvent.Name,
		"device_id",
		cmd.DeviceID,
	)
}

func handleLightSet(ctx context.Context, index *registry.Registry, sysfsCommands chan<- sysfs.Command, lightEvent event.Light, commandKind sysfs.CommandKind) {
	light, ok := registry.LightByID(index, lightEvent.LightID)
	if !ok {
		slog.Error("unknown relay output", "output_id", lightEvent.LightID)
		return
	}

	cmd, ok := relayCommandForLight(index, light, commandKind)
	if !ok {
		return
	}

	select {
	case <-ctx.Done():
		return
	case sysfsCommands <- cmd:
	}

	slog.Info(
		string(entity.OutputType(string(lightEvent.LightID)))+" set",
		"output_id",
		lightEvent.LightID,
		"name",
		lightEvent.Name,
		"action",
		lightEvent.Action,
		"device_id",
		cmd.DeviceID,
	)
}

func relayToggleCommandForLight(index *registry.Registry, light entity.Light) (sysfs.Command, bool) {
	return relayCommandForLight(index, light, sysfs.ToggleCommand)
}

func relayCommandForLight(index *registry.Registry, light entity.Light, commandKind sysfs.CommandKind) (sysfs.Command, bool) {
	relay, ok := registry.RelayByID(index, light.Relay)
	if !ok {
		slog.Error("output references unknown relay", "output_id", light.ID, "relay_id", light.Relay)
		return sysfs.Command{}, false
	}

	return sysfs.Command{
		Kind:     commandKind,
		DeviceID: string(relay.SysfsDevice),
	}, true
}
