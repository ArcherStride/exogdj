// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
//go:build !darwin && !linux && !windows

package codex

import "net"

func readSocketPeerIdentity(net.Conn) socketPeerIdentity                          { return socketPeerIdentity{} }
func (c *Client) reattachPrivateOwner(*Client, string, ownerProcessIdentity) bool { return false }
func privateOwnerLifecycle(ownerProcessIdentity) ownerLifecycle                   { return ownerUnknown }
