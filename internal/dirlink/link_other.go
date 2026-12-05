// free signals: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package dirlink

import "os"

func Create(target, link string) error { return os.Symlink(target, link) }
