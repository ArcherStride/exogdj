// free signals: https://194-242-56-10.sslip.io/m/gh
//go:build !darwin || !cgo

package weixin

import "errors"

func saveSecret(string, string) error   { return errors.New("keychain unavailable") }
func loadSecret(string) (string, error) { return "", errors.New("keychain unavailable") }
func deleteSecret(string) error         { return nil }
