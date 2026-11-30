package printer

import (
	"errors"
	"io"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type Device struct {
	Path string

	mu    sync.Mutex
	queue chan struct{}
	max   int
}

func New(path string, maxConcurrent int) *Device {
	if maxConcurrent <= 0 {
		maxConcurrent = 4
	}
	return &Device{Path: path, queue: make(chan struct{}, maxConcurrent), max: maxConcurrent}
}

var ErrBusy = errors.New("printer: queue full")

var ErrNoDevice = errors.New("printer: device absent")

var ErrTimeout = errors.New("printer: write timed out")

// writerOnly hides the ReadFrom method of *os.File. Without it, io.Copy uses
// splice(2) when the source is a TCP socket; splice does not work with a
// character device (usblp) and fails with "splice: invalid argument".
type writerOnly struct{ io.Writer }

func copyJob(dst io.Writer, src io.Reader, max int64) (int64, error) {
	return io.Copy(dst, io.LimitReader(src, max))
}

func (d *Device) WriteJob(src io.Reader, max int64, deadline time.Duration) (int64, error) {
	select {
	case d.queue <- struct{}{}:
		defer func() { <-d.queue }()
	default:
		return 0, ErrBusy
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	if _, err := os.Stat(d.Path); err != nil {
		return 0, ErrNoDevice
	}
	fd, err := os.OpenFile(d.Path, os.O_WRONLY|syscall.O_NOCTTY, 0)
	if err != nil {
		return 0, err
	}
	defer fd.Close()

	// Closing the descriptor from another goroutine unblocks a write(2) stuck
	// on USB and keeps the queue from hanging forever.
	var timedOut atomic.Bool
	timer := time.AfterFunc(deadline, func() {
		timedOut.Store(true)
		_ = fd.Close()
	})
	defer timer.Stop()

	n, err := copyJob(writerOnly{fd}, src, max)
	if timedOut.Load() {
		return n, ErrTimeout
	}
	return n, err
}
