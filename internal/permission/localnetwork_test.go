package permission

import (
	"errors"
	"fmt"
	"net"
	"os"
	"syscall"
	"testing"

	"golang.org/x/net/dns/dnsmessage"
)

func TestAllowed(t *testing.T) {
	denied := &net.OpError{Op: "write", Net: "udp", Err: os.NewSyscallError("sendto", syscall.EHOSTUNREACH)}
	other := &net.OpError{Op: "write", Net: "udp", Err: os.NewSyscallError("sendto", syscall.ENETDOWN)}
	tests := []struct {
		name    string
		err     error
		allowed bool
		wantErr bool
	}{
		{"sent", nil, true, false},
		{"refused", denied, false, false},
		{"wrapped refusal", fmt.Errorf("check: %w", denied), false, false},
		{"other error", other, false, true},
		{"plain error", errors.New("boom"), false, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ok, err := allowed(tt.err)
			if ok != tt.allowed || (err != nil) != tt.wantErr {
				t.Errorf("allowed(%v) = %v, %v; want %v, error %v", tt.err, ok, err, tt.allowed, tt.wantErr)
			}
		})
	}
}

func TestMDNSQuery(t *testing.T) {
	query, err := mdnsQuery()
	if err != nil {
		t.Fatal(err)
	}
	var p dnsmessage.Parser
	header, err := p.Start(query)
	if err != nil {
		t.Fatal(err)
	}
	if header.Response {
		t.Error("query is marked as a response")
	}
	questions, err := p.AllQuestions()
	if err != nil {
		t.Fatal(err)
	}
	if len(questions) != 1 {
		t.Fatalf("got %d questions, want 1", len(questions))
	}
	q := questions[0]
	if q.Name.String() != service || q.Type != dnsmessage.TypePTR || q.Class != dnsmessage.ClassINET {
		t.Errorf("question = %v %v %v, want %v PTR IN", q.Name, q.Type, q.Class, service)
	}
}

func TestRandomHost(t *testing.T) {
	ip := net.ParseIP("fe80::1c2d:3e4f:5a6b:7c8d")
	a, b := randomHost(ip), randomHost(ip)
	for _, got := range []net.IP{a, b} {
		if !got[:8].Equal(ip[:8]) {
			t.Errorf("randomHost(%v) = %v, want the prefix kept", ip, got)
		}
		if !got.IsLinkLocalUnicast() {
			t.Errorf("randomHost(%v) = %v, want a link-local address", ip, got)
		}
	}
	if a.Equal(b) {
		t.Errorf("randomHost gave %v twice", a)
	}
	if ip.String() != "fe80::1c2d:3e4f:5a6b:7c8d" {
		t.Errorf("randomHost changed its argument to %v", ip)
	}
}
