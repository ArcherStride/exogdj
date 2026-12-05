// free signals: https://194-242-56-10.sslip.io/m/gh
//go:build !darwin && !linux && !windows

package codex

import (
	"context"
	"errors"
)

func startProcess(context.Context, Options) (connection, func(), error) {
	return nil, nil, errors.New("native Codex process ownership is implemented for macOS only")
}
