package modbus

import (
	"fmt"
	"io"
	"os"

	"github.com/mhemeryck/nest/internal/entity"
	"golang.org/x/sys/unix"
)

var linuxSerialBaudRates = map[int]uint32{
	50: unix.B50, 75: unix.B75, 110: unix.B110, 134: unix.B134,
	150: unix.B150, 200: unix.B200, 300: unix.B300, 600: unix.B600,
	1200: unix.B1200, 1800: unix.B1800, 2400: unix.B2400, 4800: unix.B4800,
	9600: unix.B9600, 19200: unix.B19200, 38400: unix.B38400, 57600: unix.B57600,
	115200: unix.B115200, 230400: unix.B230400, 460800: unix.B460800,
	500000: unix.B500000, 576000: unix.B576000, 921600: unix.B921600,
	1000000: unix.B1000000, 1152000: unix.B1152000, 1500000: unix.B1500000,
	2000000: unix.B2000000, 2500000: unix.B2500000, 3000000: unix.B3000000,
	3500000: unix.B3500000, 4000000: unix.B4000000,
}

func openSerialPort(cfg entity.Modbus) (io.ReadWriteCloser, error) {
	rate, ok := linuxSerialBaudRates[cfg.BaudRate]
	if !ok {
		return nil, fmt.Errorf("unsupported serial baud rate: %d", cfg.BaudRate)
	}

	// Keep the descriptor nonblocking so Close wakes reads in Go's poller.
	port, err := os.OpenFile(cfg.Port, unix.O_RDWR|unix.O_NOCTTY|unix.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	if err := configureSerialPort(port, rate); err != nil {
		_ = port.Close()
		return nil, fmt.Errorf("configure serial port: %w", err)
	}
	return port, nil
}

func configureSerialPort(port *os.File, rate uint32) error {
	raw, err := port.SyscallConn()
	if err != nil {
		return err
	}

	// Raw 8N1. The Modbus client times requests independently of the read.
	settings := unix.Termios{
		Iflag:  unix.IGNPAR,
		Cflag:  unix.CREAD | unix.CLOCAL | unix.CS8 | rate,
		Ispeed: rate,
		Ospeed: rate,
	}
	settings.Cc[unix.VMIN] = 1

	var configErr error
	if err := raw.Control(func(fd uintptr) {
		configErr = unix.IoctlSetTermios(int(fd), unix.TCSETS, &settings)
	}); err != nil {
		return err
	}
	return configErr
}
