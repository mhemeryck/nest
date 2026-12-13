//go:build !linux

package modbus

import (
	"io"

	"github.com/mhemeryck/nest/internal/entity"
	"github.com/tarm/serial"
)

func openSerialPort(cfg entity.Modbus) (io.ReadWriteCloser, error) {
	port, err := serial.OpenPort(&serial.Config{
		Name:        cfg.Port,
		Baud:        cfg.BaudRate,
		ReadTimeout: cfg.Timeout,
	})
	if err != nil {
		return nil, err
	}
	return port, nil
}
