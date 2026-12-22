package registry

import (
	"slices"

	"github.com/mhemeryck/nest/internal/entity"
)

type Registry struct {
	sysfsRoot                         string
	sysfsPollIntervals                entity.PollIntervals
	mqtt                              entity.MQTT
	modbus                            entity.Modbus
	coverControl                      entity.CoverControl
	lights                            []entity.Light
	covers                            []entity.Cover
	locks                             []entity.Lock
	locksByID                         map[entity.LockID]entity.Lock
	coversByID                        map[entity.CoverID]entity.Cover
	coversByRelayID                   map[entity.RelayID]entity.Cover
	remoteTargetBindings              []entity.Binding
	digitalInputsByDevice             map[entity.SysfsDeviceID]entity.DigitalInput
	pushButtonsByID                   map[entity.PushButtonID]entity.PushButton
	pushButtonsByInputID              map[entity.DigitalInputID][]entity.PushButton
	lightsByID                        map[entity.LightID]entity.Light
	lightsByRelayID                   map[entity.RelayID][]entity.Light
	bindingsBySourceID                map[entity.ID][]entity.Binding
	remoteSourceBindingsBySourceID    map[entity.ID][]entity.Binding
	remoteTargetBindingsBySourceID    map[entity.ID][]entity.Binding
	modbusEventSignalsByCoil          map[int]entity.ModbusEventSignal
	modbusEventSignalWritesBySourceID map[entity.ID][]entity.ModbusEventSignalWrite
	modbusStatePointsByEntityID       map[entity.ID][]entity.ModbusStatePoint
	modbusStatePollsByCoil            map[modbusCoilKey]entity.ModbusStatePoll
	relaysByID                        map[entity.RelayID]entity.Relay
	relaysByDevice                    map[entity.SysfsDeviceID]entity.Relay
}

type modbusCoilKey struct {
	unitID uint8
	coil   uint16
}

func Build(root *entity.Root) *Registry {
	index := &Registry{
		sysfsRoot:                         root.SysfsRoot,
		sysfsPollIntervals:                root.SysfsPollIntervals,
		mqtt:                              root.MQTT,
		modbus:                            copyModbus(root.Modbus),
		coverControl:                      root.CoverControl,
		lights:                            slices.Clone(root.Lights),
		covers:                            slices.Clone(root.Covers),
		locks:                             slices.Clone(root.Locks),
		locksByID:                         make(map[entity.LockID]entity.Lock),
		coversByID:                        make(map[entity.CoverID]entity.Cover, len(root.Covers)),
		coversByRelayID:                   make(map[entity.RelayID]entity.Cover, 2*len(root.Covers)),
		remoteTargetBindings:              slices.Clone(root.RemoteTargetBindings),
		digitalInputsByDevice:             make(map[entity.SysfsDeviceID]entity.DigitalInput, len(root.DigitalInputs)),
		pushButtonsByID:                   make(map[entity.PushButtonID]entity.PushButton, len(root.PushButtons)),
		pushButtonsByInputID:              make(map[entity.DigitalInputID][]entity.PushButton),
		lightsByID:                        make(map[entity.LightID]entity.Light, len(root.Lights)),
		lightsByRelayID:                   make(map[entity.RelayID][]entity.Light),
		bindingsBySourceID:                make(map[entity.ID][]entity.Binding),
		remoteSourceBindingsBySourceID:    make(map[entity.ID][]entity.Binding),
		remoteTargetBindingsBySourceID:    make(map[entity.ID][]entity.Binding),
		modbusEventSignalsByCoil:          make(map[int]entity.ModbusEventSignal, len(root.Modbus.EventSignals)),
		modbusEventSignalWritesBySourceID: make(map[entity.ID][]entity.ModbusEventSignalWrite),
		modbusStatePointsByEntityID:       make(map[entity.ID][]entity.ModbusStatePoint),
		modbusStatePollsByCoil:            make(map[modbusCoilKey]entity.ModbusStatePoll, len(root.Modbus.StatePolls)),
		relaysByID:                        make(map[entity.RelayID]entity.Relay, len(root.Relays)),
		relaysByDevice:                    make(map[entity.SysfsDeviceID]entity.Relay, len(root.Relays)),
	}

	for _, input := range root.DigitalInputs {
		index.digitalInputsByDevice[input.SysfsDevice] = input
	}

	for _, button := range root.PushButtons {
		index.pushButtonsByID[button.ID] = button
		index.pushButtonsByInputID[button.Input] = append(index.pushButtonsByInputID[button.Input], button)
	}

	for _, light := range root.Lights {
		index.lightsByID[light.ID] = light
		index.lightsByRelayID[light.Relay] = append(index.lightsByRelayID[light.Relay], light)
	}

	for _, lock := range root.Locks {
		index.locksByID[lock.ID] = lock
	}
	for _, cover := range root.Covers {
		index.coversByID[cover.ID] = cover
		index.coversByRelayID[cover.OpenRelay] = cover
		index.coversByRelayID[cover.CloseRelay] = cover
	}

	for _, relay := range root.Relays {
		index.relaysByID[relay.ID] = relay
		index.relaysByDevice[relay.SysfsDevice] = relay
	}

	for _, binding := range root.Bindings {
		index.bindingsBySourceID[binding.Source] = append(index.bindingsBySourceID[binding.Source], binding)
	}

	for _, binding := range root.RemoteSourceBindings {
		index.remoteSourceBindingsBySourceID[binding.Source] = append(index.remoteSourceBindingsBySourceID[binding.Source], binding)
	}

	for _, binding := range root.RemoteTargetBindings {
		index.remoteTargetBindingsBySourceID[binding.Source] = append(index.remoteTargetBindingsBySourceID[binding.Source], binding)
	}

	for _, signal := range root.Modbus.EventSignals {
		index.modbusEventSignalsByCoil[signal.Coil] = signal
	}
	for _, write := range root.Modbus.EventSignalWrites {
		index.modbusEventSignalWritesBySourceID[write.Source] = append(index.modbusEventSignalWritesBySourceID[write.Source], write)
	}
	for _, point := range root.Modbus.StatePoints {
		index.modbusStatePointsByEntityID[point.Entity] = append(index.modbusStatePointsByEntityID[point.Entity], point)
	}
	for _, poll := range root.Modbus.StatePolls {
		index.modbusStatePollsByCoil[modbusCoilKey{unitID: poll.UnitID, coil: poll.Coil}] = poll
	}

	return index
}

func SysfsRoot(reg *Registry) string {
	return reg.sysfsRoot
}

func SysfsPollIntervals(reg *Registry) entity.PollIntervals {
	return reg.sysfsPollIntervals
}

func MQTT(reg *Registry) entity.MQTT {
	return reg.mqtt
}

func Modbus(reg *Registry) entity.Modbus {
	return copyModbus(reg.modbus)
}

func Locks(reg *Registry) []entity.Lock { return slices.Clone(reg.locks) }
func LockByID(reg *Registry, id entity.LockID) (entity.Lock, bool) {
	lock, ok := reg.locksByID[id]
	return lock, ok
}

func Lights(reg *Registry) []entity.Light {
	return slices.Clone(reg.lights)
}

func CoverControl(reg *Registry) entity.CoverControl {
	return reg.coverControl
}

func Covers(reg *Registry) []entity.Cover {
	return slices.Clone(reg.covers)
}

func CoverByID(reg *Registry, coverID entity.CoverID) (entity.Cover, bool) {
	cover, ok := reg.coversByID[coverID]
	return cover, ok
}

func CoverByRelay(reg *Registry, relayID entity.RelayID) (entity.Cover, bool) {
	cover, ok := reg.coversByRelayID[relayID]
	return cover, ok
}

func RemoteTargetBindings(reg *Registry) []entity.Binding {
	return slices.Clone(reg.remoteTargetBindings)
}

func copyModbus(modbus entity.Modbus) entity.Modbus {
	return entity.Modbus{
		Mode:              modbus.Mode,
		Port:              modbus.Port,
		BaudRate:          modbus.BaudRate,
		Timeout:           modbus.Timeout,
		PollInterval:      modbus.PollInterval,
		UnitID:            modbus.UnitID,
		EventSignals:      slices.Clone(modbus.EventSignals),
		StatePoints:       slices.Clone(modbus.StatePoints),
		EventSignalWrites: slices.Clone(modbus.EventSignalWrites),
		StatePolls:        slices.Clone(modbus.StatePolls),
	}
}

func SysfsDeviceIDs(index *Registry) []entity.SysfsDeviceID {
	deviceIDs := make([]entity.SysfsDeviceID, 0, len(index.digitalInputsByDevice)+len(index.relaysByDevice))
	for deviceID := range index.digitalInputsByDevice {
		deviceIDs = append(deviceIDs, deviceID)
	}
	for deviceID := range index.relaysByDevice {
		deviceIDs = append(deviceIDs, deviceID)
	}

	slices.Sort(deviceIDs)

	return deviceIDs
}

func DigitalInputBySysfsDevice(index *Registry, deviceID entity.SysfsDeviceID) (entity.DigitalInput, bool) {
	input, ok := index.digitalInputsByDevice[deviceID]
	return input, ok
}

func PushButtonsByInput(index *Registry, inputID entity.DigitalInputID) []entity.PushButton {
	return slices.Clone(index.pushButtonsByInputID[inputID])
}

func BindingsByButton(index *Registry, buttonID entity.PushButtonID) []entity.Binding {
	return BindingsBySource(index, entity.ID(buttonID))
}

func BindingsBySource(index *Registry, sourceID entity.ID) []entity.Binding {
	return slices.Clone(index.bindingsBySourceID[sourceID])
}

func RemoteSourceBindingsByButton(index *Registry, buttonID entity.PushButtonID) []entity.Binding {
	return RemoteSourceBindingsBySource(index, entity.ID(buttonID))
}

func RemoteSourceBindingsBySource(index *Registry, sourceID entity.ID) []entity.Binding {
	return slices.Clone(index.remoteSourceBindingsBySourceID[sourceID])
}

func RemoteTargetBindingsByButton(index *Registry, buttonID entity.PushButtonID) []entity.Binding {
	return RemoteTargetBindingsBySource(index, entity.ID(buttonID))
}

func RemoteTargetBindingsBySource(index *Registry, sourceID entity.ID) []entity.Binding {
	return slices.Clone(index.remoteTargetBindingsBySourceID[sourceID])
}

func ModbusEventSignalByCoil(index *Registry, coil uint16) (entity.ModbusEventSignal, bool) {
	signal, ok := index.modbusEventSignalsByCoil[int(coil)]
	return signal, ok
}

func ModbusEventSignalWritesBySource(index *Registry, sourceID entity.ID) []entity.ModbusEventSignalWrite {
	return slices.Clone(index.modbusEventSignalWritesBySourceID[sourceID])
}

func ModbusStatePointsByEntity(index *Registry, entityID entity.ID) []entity.ModbusStatePoint {
	return slices.Clone(index.modbusStatePointsByEntityID[entityID])
}

func ModbusStatePollByCoil(index *Registry, unitID uint8, coil uint16) (entity.ModbusStatePoll, bool) {
	poll, ok := index.modbusStatePollsByCoil[modbusCoilKey{unitID: unitID, coil: coil}]
	return poll, ok
}

func LightByID(index *Registry, lightID entity.LightID) (entity.Light, bool) {
	light, ok := index.lightsByID[lightID]
	return light, ok
}

func LightsByRelay(index *Registry, relayID entity.RelayID) []entity.Light {
	return slices.Clone(index.lightsByRelayID[relayID])
}

func RelayByID(index *Registry, relayID entity.RelayID) (entity.Relay, bool) {
	relay, ok := index.relaysByID[relayID]
	return relay, ok
}

func RelayBySysfsDevice(index *Registry, deviceID entity.SysfsDeviceID) (entity.Relay, bool) {
	relay, ok := index.relaysByDevice[deviceID]
	return relay, ok
}
