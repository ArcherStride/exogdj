// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
//go:build !darwin || !cgo

package telegram

import (
	"net/http"
	"net/url"
)

func systemProxy(req *http.Request) (*url.URL, error) { return http.ProxyFromEnvironment(req) }
