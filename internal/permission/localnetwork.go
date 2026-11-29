// Package permission asks for and checks the operating system permissions
// the app needs.
package permission

import (
	"errors"
	"math/rand/v2"
	"net"
	"syscall"

	"golang.org/x/net/dns/dnsmessage"
)

// service is the DNS-SD service type MPCs advertise.
const service = "_inmusic-device._tcp.local."

// mdnsAddr is the IPv4 mDNS multicast group.
var mdnsAddr = &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}

// RequestLocalNetwork makes the system ask the user for local network access,
// if it hasn't asked before. Nothing tells whether it did, so follow it with
// CheckLocalNetwork.
//
// It connects UDP sockets to random link-local IPv6 addresses, which raises
// the alert without sending any traffic (Apple's TN3179).
func RequestLocalNetwork() {
	ifaces, err := net.Interfaces()
	if err != nil {
		return
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagBroadcast == 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP.To4() != nil || !ipNet.IP.IsLinkLocalUnicast() {
				continue
			}
			for range 2 {
				// Port 9 is the discard service, should anything be sent.
				conn, err := net.DialUDP("udp6", nil, &net.UDPAddr{IP: randomHost(ipNet.IP), Port: 9, Zone: iface.Name})
				if err == nil {
					conn.Close()
				}
			}
		}
	}
}

// CheckLocalNetwork reports whether the app may reach the local network. It
// sends one mDNS query for MPCs, so call it only once the user has asked for
// access: on macOS, the first query raises the system's alert.
func CheckLocalNetwork() (bool, error) {
	query, err := mdnsQuery()
	if err != nil {
		return false, err
	}
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{})
	if err != nil {
		return false, err
	}
	defer conn.Close()
	_, err = conn.WriteToUDP(query, mdnsAddr)
	return allowed(err)
}

// allowed interprets the result of sending to the local network. macOS
// refuses the send with EHOSTUNREACH while the app has no access.
func allowed(sendErr error) (bool, error) {
	switch {
	case sendErr == nil:
		return true, nil
	case errors.Is(sendErr, syscall.EHOSTUNREACH):
		return false, nil
	default:
		return false, sendErr
	}
}

// mdnsQuery returns an mDNS query for the PTR records of service.
func mdnsQuery() ([]byte, error) {
	name, err := dnsmessage.NewName(service)
	if err != nil {
		return nil, err
	}
	b := dnsmessage.NewBuilder(nil, dnsmessage.Header{})
	if err := b.StartQuestions(); err != nil {
		return nil, err
	}
	if err := b.Question(dnsmessage.Question{Name: name, Type: dnsmessage.TypePTR, Class: dnsmessage.ClassINET}); err != nil {
		return nil, err
	}
	return b.Finish()
}

// randomHost returns ip with a random interface ID (its last 64 bits).
func randomHost(ip net.IP) net.IP {
	out := make(net.IP, net.IPv6len)
	copy(out, ip.To16())
	for i := 8; i < net.IPv6len; i++ {
		out[i] = byte(rand.Uint32())
	}
	return out
}
