// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package caelisruntime

import "os"

func executableFile(_ string, info os.FileInfo) bool {
	return info.Mode().IsRegular() && info.Mode()&0111 != 0
}
