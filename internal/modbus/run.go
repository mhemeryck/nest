package modbus

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"slices"

	"github.com/mhemeryck/nest/internal/entity"
	modbusone "github.com/xiegeo/modbusone"
)

type CommandKind string

const (
	WriteCoilCommandKind    CommandKind = "write_coil"
	ReadCoilCommandKind     CommandKind = "read_coil"
	SetCoilStateCommandKind CommandKind = "set_coil_state"
)

type Command struct {
	Kind   CommandKind
	UnitID uint8
	Coil   uint16
	Value  bool
}

func WriteCoilCommand(unitID uint8, coil uint16, value bool) Command {
	return Command{Kind: WriteCoilCommandKind, UnitID: unitID, Coil: coil, Value: value}
}

func ReadCoilCommand(unitID uint8, coil uint16) Command {
	return Command{Kind: ReadCoilCommandKind, UnitID: unitID, Coil: coil}
}

func SetCoilStateCommand(coil uint16, value bool) Command {
	return Command{Kind: SetCoilStateCommandKind, Coil: coil, Value: value}
}

type EventKind string

const (
	WriteSucceededEventKind EventKind = "write_succeeded"
	WriteFailedEventKind    EventKind = "write_failed"
	CoilReadEventKind       EventKind = "coil_read"
	ReadFailedEventKind     EventKind = "read_failed"
	StateUpdatedEventKind   EventKind = "state_updated"
)

type Event struct {
	Kind   EventKind
	UnitID uint8
	Coil   uint16
	Value  bool
	Error  string
}

func Run(
	ctx context.Context,
	cfg entity.Modbus,
	commands <-chan Command,
	events chan<- Event,
	done chan<- struct{},
) {
	defer close(done)

	if err := validateConfig(cfg); err != nil {
		slog.Error("invalid modbus configuration", "error", err)
		return
	}

	slog.Info("opening modbus serial port", "port", cfg.Port, "mode", cfg.Mode, "baudrate", cfg.BaudRate)
	serialContext, err := openSerialContext(cfg)
	if err != nil {
		slog.Error("open modbus serial port", "port", cfg.Port, "error", err)
		return
	}
	slog.Info("modbus serial port opened", "port", cfg.Port, "mode", cfg.Mode)

	switch cfg.Mode {
	case entity.ModbusModeMaster:
		runMaster(ctx, serialContext, cfg, commands, events)
	case entity.ModbusModeSlave:
		runSlave(ctx, serialContext, cfg, commands, events)
	default:
		slog.Warn("unsupported modbus mode", "mode", cfg.Mode)
		return
	}
}

func openSerialContext(cfg entity.Modbus) (modbusone.SerialContext, error) {
	connection, err := openSerialPort(cfg)
	if err != nil {
		return nil, err
	}

	return modbusone.NewSerialContext(connection, int64(cfg.BaudRate)), nil
}

func validateConfig(cfg entity.Modbus) error {
	if !slices.Contains([]entity.ModbusMode{entity.ModbusModeMaster, entity.ModbusModeSlave}, cfg.Mode) {
		return fmt.Errorf("modbus runtime mode is not supported: %q", cfg.Mode)
	}
	if cfg.Port == "" {
		return fmt.Errorf("modbus port is not configured")
	}
	if cfg.BaudRate <= 0 {
		return fmt.Errorf("modbus baud rate must be positive: %d", cfg.BaudRate)
	}
	return nil
}

func sendEvent(ctx context.Context, events chan<- Event, event Event) bool {
	select {
	case events <- event:
		return true
	case <-ctx.Done():
		return false
	}
}

func unexpectedShutdownError(err error) bool {
	return err != nil &&
		!errors.Is(err, context.Canceled) &&
		!errors.Is(err, os.ErrClosed) &&
		!errors.Is(err, io.ErrClosedPipe)
}
