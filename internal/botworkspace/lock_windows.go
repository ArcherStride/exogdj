// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
package botworkspace

import (
	"errors"
	"golang.org/x/sys/windows"
	"os"
)

func tryConfigLock(file *os.File) (bool, error) {
	err := windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
	return errors.Is(err, windows.ERROR_LOCK_VIOLATION), err
}
