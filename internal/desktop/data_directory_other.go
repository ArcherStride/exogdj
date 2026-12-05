// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build !darwin && !windows

package desktop

import "os"

func nativeDataDirectoryBase() (string, error) { return os.UserConfigDir() }
func environmentNotebookHomes() []string       { return nil }
