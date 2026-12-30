package linkpreview

import (
	"context"
	"net"
	"net/url"
	"testing"
)

func TestRejectsPrivateLinkTargets(t *testing.T) {
	for _, address := range []net.IP{
		net.ParseIP("127.0.0.1"),
		net.ParseIP("10.0.0.1"),
		net.ParseIP("172.16.0.1"),
		net.ParseIP("192.168.1.1"),
		net.ParseIP("169.254.1.1"),
		net.ParseIP("198.18.0.1"),
		net.ParseIP("2001:db8::1"),
	} {
		if publicIP(address) {
			t.Fatalf("publicIP(%s) = true", address)
		}
	}
	parsed, _ := url.Parse("http://127.0.0.1/internal")
	if err := validateURL(context.Background(), parsed); err == nil {
		t.Fatal("validateURL() accepted a loopback target")
	}
}
