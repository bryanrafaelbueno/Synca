package server

import "testing"

func TestValidateListenAddrAcceptsLoopback(t *testing.T) {
	allowed := []string{
		"localhost:7373",
		"127.0.0.1:7373",
		"[::1]:7373",
	}
	for _, addr := range allowed {
		if err := validateListenAddr(addr); err != nil {
			t.Errorf("validateListenAddr(%q) returned error: %v", addr, err)
		}
	}
}

func TestValidateListenAddrRejectsPublicBind(t *testing.T) {
	denied := []string{
		"0.0.0.0:7373",
		":7373",
		"192.168.1.10:7373",
		"[::]:7373",
		"example.com:7373",
	}
	for _, addr := range denied {
		if err := validateListenAddr(addr); err == nil {
			t.Errorf("validateListenAddr(%q) accepted a non-loopback bind", addr)
		}
	}
}
