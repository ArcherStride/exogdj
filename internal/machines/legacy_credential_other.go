// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
//go:build !darwin || !cgo

package machines

// Legacy non-macOS profiles had no platform Keychain account.
func DeleteLegacyCredential(string) error { return nil }
