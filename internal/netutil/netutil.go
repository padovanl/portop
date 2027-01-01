// Package netutil decodes the hex-encoded address/port fields used by
// Linux's /proc/net/{tcp,tcp6,udp,udp6} pseudo-files.
package netutil

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net"
	"strconv"
	"strings"
)

// ParseHexAddr decodes a "HEXADDR:HEXPORT" field (as found in /proc/net/tcp
// and friends) into an IP and a port. It supports both the 8-hex-digit
// IPv4 form and the 32-hex-digit IPv6 form.
func ParseHexAddr(field string) (net.IP, uint16, error) {
	return parseHexAddr(field, binary.NativeEndian)
}

// parseHexAddr decodes an address printed by a kernel whose byte order is
// order. The kernel prints each 32-bit word of the address, held in
// network byte order in memory, as a number in its own byte order: on a
// little-endian machine 127.0.0.1 reads 0100007F, on a big-endian one
// (s390x) 7F000001.
func parseHexAddr(field string, order binary.ByteOrder) (net.IP, uint16, error) {
	parts := strings.SplitN(field, ":", 2)
	if len(parts) != 2 {
		return nil, 0, fmt.Errorf("netutil: malformed address field %q", field)
	}
	ipHex, portHex := parts[0], parts[1]

	port, err := strconv.ParseUint(portHex, 16, 16)
	if err != nil {
		return nil, 0, fmt.Errorf("netutil: bad port in %q: %w", field, err)
	}

	raw, err := hex.DecodeString(ipHex)
	if err != nil {
		return nil, 0, fmt.Errorf("netutil: bad address in %q: %w", field, err)
	}
	if len(raw) != 4 && len(raw) != 16 {
		return nil, 0, fmt.Errorf("netutil: unexpected address length %d in %q", len(raw), field)
	}

	// Each word of the hex string is a number; laying it out in memory in
	// the kernel's byte order gives back the address bytes.
	ip := make(net.IP, len(raw))
	for i := 0; i < len(raw); i += 4 {
		order.PutUint32(ip[i:], binary.BigEndian.Uint32(raw[i:]))
	}
	if len(ip) == 4 {
		ip = net.IPv4(ip[0], ip[1], ip[2], ip[3])
	}
	return ip, uint16(port), nil
}
