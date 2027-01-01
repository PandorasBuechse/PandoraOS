// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package zuschauer

import (
	"net"
	"net/netip"
	"syscall"
)

// multicastUeber: c's multicasts leave through the adapter with this address, not the one Windows likes best.
func multicastUeber(c *net.UDPConn, von netip.Addr) error {
	r, err := c.SyscallConn()
	if err != nil {
		return err
	}
	var e error
	if err = r.Control(func(h uintptr) {
		e = syscall.SetsockoptInet4Addr(syscall.Handle(h), syscall.IPPROTO_IP, syscall.IP_MULTICAST_IF, von.As4())
	}); err != nil {
		return err
	}
	return e
}
