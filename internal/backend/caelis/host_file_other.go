// free signals: https://194-242-56-10.sslip.io/m/gh
//go:build !windows

package caelis

func readDiscoveryFile(path string, limit int64) ([]byte, error) { return readHostFile(path, limit) }

func readHostFile(path string, limit int64) ([]byte, error) { return privateRead(path, limit) }
