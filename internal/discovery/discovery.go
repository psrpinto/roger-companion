// Package discovery finds MPCs on the local network with mDNS.
package discovery

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"time"
)

// Service is the DNS-SD service type MPCs advertise.
const Service = "_inmusic-device._tcp"

// ErrDenied means the system refused the app local network access.
var ErrDenied = errors.New("local network access denied")

const (
	// interval is how often Browse looks for devices.
	interval = 5 * time.Second
	// timeout is how long each search waits for devices to answer.
	timeout = 2 * time.Second
	// missedRounds is how many searches in a row a device may miss before
	// it's dropped.
	missedRounds = 3
)

// Device is an MPC found on the network.
type Device struct {
	// ID identifies the device: its device-instance-guid, or its instance
	// name if it doesn't advertise one.
	ID string
	// Name is the name it advertises, e.g. "MPC X SE 1234567890".
	Name string
	// Host is its host name, e.g. "mpc-x-se.local".
	Host string
}

// Browse looks for devices until ctx is done. After each search it calls
// update with the devices found recently, sorted by name, and the search's
// error, if any.
func Browse(ctx context.Context, update func([]Device, error)) {
	known := newSet()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		found, err := search(ctx)
		if ctx.Err() != nil {
			return
		}
		known.update(time.Now(), found)
		update(known.list(), err)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// newDevice returns the device advertised as instance on host, with the TXT
// record's fields txt ("key=value").
func newDevice(instance, host string, txt []string) Device {
	d := Device{ID: instance, Name: instance, Host: strings.TrimSuffix(host, ".")}
	for _, field := range txt {
		key, value, _ := strings.Cut(field, "=")
		value = strings.Join(strings.Fields(value), " ")
		if value == "" {
			continue
		}
		switch key {
		case "device-instance-guid":
			d.ID = value
		case "device-name":
			d.Name = value
		}
	}
	return d
}

// parseTXT returns the fields of a TXT record in wire format: each one is a
// length byte followed by that many bytes.
func parseTXT(record []byte) []string {
	var fields []string
	for len(record) > 0 {
		n := int(record[0])
		record = record[1:]
		if n > len(record) {
			break
		}
		fields = append(fields, string(record[:n]))
		record = record[n:]
	}
	return fields
}

// set is the devices seen recently.
type set struct {
	devices  map[string]Device
	lastSeen map[string]time.Time
}

func newSet() *set {
	return &set{devices: map[string]Device{}, lastSeen: map[string]time.Time{}}
}

// update records the devices found at now, and drops those that missed the
// last missedRounds searches.
func (s *set) update(now time.Time, found []Device) {
	for _, d := range found {
		s.devices[d.ID] = d
		s.lastSeen[d.ID] = now
	}
	for id, seen := range s.lastSeen {
		if now.Sub(seen) >= missedRounds*interval {
			delete(s.devices, id)
			delete(s.lastSeen, id)
		}
	}
}

// list returns the devices sorted by name, then ID.
func (s *set) list() []Device {
	list := make([]Device, 0, len(s.devices))
	for _, d := range s.devices {
		list = append(list, d)
	}
	slices.SortFunc(list, func(a, b Device) int {
		return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.ID, b.ID))
	})
	return list
}
