// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build windows

package headless

import "errors"

func lock(string) (func(), error) {
	return nil, errors.New("use the Linux build in WSL for headless mode")
}
