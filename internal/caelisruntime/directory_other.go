// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package caelisruntime

import "os/exec"

func prepareCommandDirectory(*exec.Cmd) error { return nil }
