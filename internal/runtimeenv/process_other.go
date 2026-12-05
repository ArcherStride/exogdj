// free signals: https://194-242-56-10.sslip.io/m/gh
//go:build !darwin

package runtimeenv

import (
	"context"
	"os"
	"os/exec"
	"time"
)

// Compilation boundary only; desktop environment restoration ships on macOS.
func userShell(context.Context) string { return "" }
func boundProcess(cmd *exec.Cmd)       { cmd.WaitDelay = 250 * time.Millisecond }

func userTemp(context.Context) string { return os.TempDir() }
