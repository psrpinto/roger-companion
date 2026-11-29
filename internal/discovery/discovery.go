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
)

// Device is an MPC found on the network.
type Device struct {
	// ID identifies the device: its device-instance-guid, or its instance
	// name if it doesn't advertise one.
	ID string
	// Name is the name it advertises, without the serial, e.g. "MPC X SE".
	Name string
	// Serial is its serial number, or empty if it doesn't advertise one.
	Serial string
	// Host is its host name, e.g. "mpc-x-se.local".
	Host string
}

// Browse looks for devices until ctx is done. It calls update with every
// device found so far, sorted by name, as soon as one is found or changes, and
// after each search with the search's error, if any. Devices aren't dropped
// when they stop answering.
func Browse(ctx context.Context, update func([]Device, error)) {
	known := newSet()
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		err := search(ctx, func(d Device) {
			if known.add(d) {
				update(known.list(), nil)
			}
		})
		if ctx.Err() != nil {
			return
		}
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
		key, raw, _ := strings.Cut(field, "=")
		value := normalize(raw)
		if value == "" {
			continue
		}
		switch key {
		case "device-instance-guid":
			d.ID = value
		case "device-name":
			// The model and the serial, separated by two spaces.
			d.Name, d.Serial = value, ""
			if model, serial, ok := strings.Cut(strings.TrimSpace(raw), "  "); ok && normalize(serial) != "" {
				d.Name, d.Serial = normalize(model), normalize(serial)
			}
		}
	}
	return d
}

// normalize trims s and collapses its runs of white space.
func normalize(s string) string {
	return strings.Join(strings.Fields(s), " ")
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

// set is the devices found, by ID.
type set map[string]Device

func newSet() set {
	return set{}
}

// add records d, and reports whether it's new or changed.
func (s set) add(d Device) bool {
	if old, ok := s[d.ID]; ok && old == d {
		return false
	}
	s[d.ID] = d
	return true
}

// list returns the devices sorted by name, then ID.
func (s set) list() []Device {
	list := make([]Device, 0, len(s))
	for _, d := range s {
		list = append(list, d)
	}
	slices.SortFunc(list, func(a, b Device) int {
		return cmp.Or(strings.Compare(a.Name, b.Name), strings.Compare(a.ID, b.ID))
	})
	return list
}
