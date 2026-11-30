// Package bridgeack defines the short exchange between the bridge and the
// panel. The bridge sends one byte after writing to USB and the panel turns
// that byte into a sentence the operator understands, so nobody has to read
// logs on the Pi.
package bridgeack

import (
	"errors"
	"io/fs"
	"syscall"

	"github.com/printserver/printserver/pkg/printer"
)

const (
	OK byte = iota
	Failure
	QueueFull
	NoDevice
	Timeout
	Permission
	Denied
)

// FromError maps a USB write error to a code the panel knows.
func FromError(err error) byte {
	switch {
	case err == nil:
		return OK
	case errors.Is(err, printer.ErrBusy):
		return QueueFull
	case errors.Is(err, printer.ErrNoDevice), errors.Is(err, fs.ErrNotExist):
		return NoDevice
	case errors.Is(err, printer.ErrTimeout):
		return Timeout
	case errors.Is(err, syscall.EPERM):
		return Denied
	case errors.Is(err, fs.ErrPermission):
		return Permission
	default:
		return Failure
	}
}

// Message returns the short text shown on the test print page.
func Message(code byte) string {
	switch code {
	case QueueFull:
		return "the printer is busy, try again"
	case NoDevice:
		return "the printer USB device was not found"
	case Timeout:
		return "the printer did not respond in time"
	case Permission:
		return "no permission on the printer file"
	case Denied:
		return "USB access blocked by the service"
	default:
		return "the printer did not confirm the job"

	}
}
