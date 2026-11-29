package discovery

import (
	"slices"
	"testing"
	"time"
)

func TestNewDevice(t *testing.T) {
	tests := []struct {
		name           string
		instance, host string
		txt            []string
		want           Device
	}{
		{
			name:     "full record",
			instance: "AA-BB-CC-DD-EE-FF-0001-MPC-X-SE--123",
			host:     "mpc-x-se.local.",
			txt:      []string{"device-name=MPC X SE  123", "device-product-id=Network MIDI", "device-instance-guid=GUID-1"},
			want:     Device{ID: "GUID-1", Name: "MPC X SE 123", Host: "mpc-x-se.local"},
		},
		{
			name:     "no TXT fields",
			instance: "AA-BB-CC-DD-EE-FF-0001-MPC-ONE--456",
			host:     "mpc-one.local.",
			want:     Device{ID: "AA-BB-CC-DD-EE-FF-0001-MPC-ONE--456", Name: "AA-BB-CC-DD-EE-FF-0001-MPC-ONE--456", Host: "mpc-one.local"},
		},
		{
			name:     "empty values",
			instance: "X",
			txt:      []string{"device-name=  ", "device-instance-guid=", "flag"},
			want:     Device{ID: "X", Name: "X"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := newDevice(tt.instance, tt.host, tt.txt); got != tt.want {
				t.Errorf("newDevice() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseTXT(t *testing.T) {
	record := []byte("\x0cname=MPC One\x00\x04flag")
	got := parseTXT(record)
	want := []string{"name=MPC One", "", "flag"}
	if !slices.Equal(got, want) {
		t.Errorf("parseTXT() = %q, want %q", got, want)
	}
	// A length past the end drops the broken field.
	if got := parseTXT([]byte("\x03ab")); len(got) != 0 {
		t.Errorf("parseTXT(truncated) = %q, want none", got)
	}
}

func TestSet(t *testing.T) {
	start := time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)
	round := func(n int) time.Time { return start.Add(time.Duration(n) * interval) }
	a := Device{ID: "a", Name: "MPC One"}
	b := Device{ID: "b", Name: "MPC Live"}
	s := newSet()

	s.update(round(0), []Device{a, b})
	assertIDs(t, s, "b", "a") // Sorted by name.

	// b misses searches, and is dropped on its third miss.
	for n := 1; n < missedRounds; n++ {
		s.update(round(n), []Device{a})
		assertIDs(t, s, "b", "a")
	}
	s.update(round(missedRounds), []Device{a})
	assertIDs(t, s, "a")

	// A device that answers again is back, with what it advertises now.
	renamed := Device{ID: "b", Name: "Studio"}
	s.update(round(missedRounds+1), []Device{renamed})
	assertIDs(t, s, "a", "b")
	if got := s.list()[1].Name; got != "Studio" {
		t.Errorf("name = %q, want %q", got, "Studio")
	}

	// A failed search finds nothing; devices last a few rounds as before.
	s.update(round(missedRounds+2), nil)
	assertIDs(t, s, "a", "b")
}

func assertIDs(t *testing.T, s *set, want ...string) {
	t.Helper()
	list := s.list()
	var got []string
	for _, d := range list {
		got = append(got, d.ID)
	}
	if len(got) != len(want) {
		t.Fatalf("devices = %v, want %v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("devices = %v, want %v", got, want)
		}
	}
}
