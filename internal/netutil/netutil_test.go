package netutil

import (
	"encoding/binary"
	"testing"
)

func TestParseHexAddrIPv4(t *testing.T) {
	ip, port, err := parseHexAddr("0100007F:0035", binary.LittleEndian)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ip.String() != "127.0.0.1" {
		t.Errorf("ip = %s, want 127.0.0.1", ip)
	}
	if port != 53 {
		t.Errorf("port = %d, want 53", port)
	}
}

func TestParseHexAddrIPv4Any(t *testing.T) {
	ip, port, err := parseHexAddr("00000000:1F90", binary.LittleEndian)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ip.String() != "0.0.0.0" {
		t.Errorf("ip = %s, want 0.0.0.0", ip)
	}
	if port != 8080 {
		t.Errorf("port = %d, want 8080", port)
	}
}

func TestParseHexAddrIPv6Loopback(t *testing.T) {
	ip, port, err := parseHexAddr("00000000000000000000000001000000:1538", binary.LittleEndian)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ip.String() != "::1" {
		t.Errorf("ip = %s, want ::1", ip)
	}
	if port != 5432 {
		t.Errorf("port = %d, want 5432", port)
	}
}

func TestParseHexAddrMalformed(t *testing.T) {
	if _, _, err := parseHexAddr("not-an-address", binary.LittleEndian); err == nil {
		t.Error("expected error for malformed field, got nil")
	}
	if _, _, err := parseHexAddr("ZZ:1", binary.LittleEndian); err == nil {
		t.Error("expected error for bad hex address, got nil")
	}
	if _, _, err := parseHexAddr("0100007F:ZZ", binary.LittleEndian); err == nil {
		t.Error("expected error for bad hex port, got nil")
	}
}

// A big-endian kernel (s390x) prints the same addresses with each 32-bit
// word in network byte order.
func TestParseHexAddrBigEndian(t *testing.T) {
	for _, c := range []struct{ field, ip string }{
		{"7F000001:0035", "127.0.0.1"},
		{"C0A80105:0016", "192.168.1.5"},
		{"00000000000000000000000000000001:0035", "::1"},
		{"20010DB8000000000000000000000001:01BB", "2001:db8::1"},
	} {
		ip, _, err := parseHexAddr(c.field, binary.BigEndian)
		if err != nil || ip.String() != c.ip {
			t.Errorf("%s = %v, %v; want %s", c.field, ip, err, c.ip)
		}
	}
	// And the little-endian forms of the same addresses.
	for _, c := range []struct{ field, ip string }{
		{"0501A8C0:0016", "192.168.1.5"},
		{"B80D0120000000000000000001000000:01BB", "2001:db8::1"},
	} {
		ip, _, err := parseHexAddr(c.field, binary.LittleEndian)
		if err != nil || ip.String() != c.ip {
			t.Errorf("%s = %v, %v; want %s", c.field, ip, err, c.ip)
		}
	}
}
