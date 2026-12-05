// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package desktop

import (
	"os"
	"syscall"
)

func openLocalRegularFile(path string) (*os.File, error) {
	fd, e := syscall.Open(path, syscall.O_RDONLY|syscall.O_NONBLOCK|syscall.O_CLOEXEC|syscall.O_NOFOLLOW, 0)
	if e != nil {
		return nil, e
	}
	return os.NewFile(uintptr(fd), path), nil
}
