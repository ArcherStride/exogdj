// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build !darwin && !linux

package runtimeinstall

import "os/exec"

// Automatic installation is unavailable on these platforms.
func configureInstallerCommand(cmd *exec.Cmd) {}
