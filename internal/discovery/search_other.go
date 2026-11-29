//go:build !darwin

package discovery

import (
	"context"
	"io"
	"log"
	"strings"

	"github.com/hashicorp/mdns"
)

// Elsewhere the app sends mDNS queries and listens for the answers itself.

func search(ctx context.Context) ([]Device, error) {
	entries := make(chan *mdns.ServiceEntry, 16)
	params := mdns.DefaultParams(Service)
	params.Entries = entries
	params.Timeout = timeout
	// Unicast answers get through Windows Firewall's default rules.
	params.WantUnicastResponse = true
	// MPCs answer over IPv4, and a failed IPv6 send would fail the search.
	params.DisableIPv6 = true
	params.Logger = log.New(io.Discard, "", 0)

	var found []Device
	done := make(chan struct{})
	go func() {
		for e := range entries {
			instance := strings.TrimSuffix(e.Name, "."+Service+".local.")
			found = append(found, newDevice(instance, e.Host, e.InfoFields))
		}
		close(done)
	}()
	err := mdns.QueryContext(ctx, params)
	close(entries)
	<-done
	return found, err
}
