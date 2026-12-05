// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build (!darwin || !cgo) && !windows

package desktop

import (
	"fmt"
	"io/fs"
	"runtime"
)

// Run deliberately fails before creating surfaces or changing preferences. A
// buildable shared core is not a working native desktop port.
func Run(_ fs.FS) error {
	return fmt.Errorf("Caelis Bot desktop is not implemented for this build (%s/%s); the current native host requires macOS with CGO_ENABLED=1; see docs/development.md", runtime.GOOS, runtime.GOARCH)
}
