// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package codex

func appServerArgs(_ Options, listen string) []string {
	return []string{"app-server", "--listen", listen}
}
