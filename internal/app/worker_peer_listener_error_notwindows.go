// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package app

import (
	"errors"
	"syscall"
)

func peerListenerAddressInUse(err error) bool {
	return errors.Is(err, syscall.EADDRINUSE)
}
