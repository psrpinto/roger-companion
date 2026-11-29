package discovery

import (
	"slices"
	"testing"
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
			want:     Device{ID: "GUID-1", Name: "MPC X SE", Serial: "123", Host: "mpc-x-se.local"},
		},
		{
			name:     "name without serial",
			instance: "X",
			host:     "studio.local",
			txt:      []string{"device-name=Studio  "},
			want:     Device{ID: "X", Name: "Studio", Host: "studio.local"},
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
	a := Device{ID: "a", Name: "MPC One"}
	b := Device{ID: "b", Name: "MPC Live"}
	s := newSet()

	if !s.add(a) || !s.add(b) {
		t.Fatal("a new device isn't reported")
	}
	assertIDs(t, s, "b", "a") // Sorted by name.

	if s.add(a) {
		t.Error("a device found again is reported")
	}

	// A device that advertises something new is updated.
	renamed := Device{ID: "b", Name: "Studio"}
	if !s.add(renamed) {
		t.Error("a renamed device isn't reported")
	}
	assertIDs(t, s, "a", "b")
	if got := s.list()[1].Name; got != "Studio" {
		t.Errorf("name = %q, want %q", got, "Studio")
	}
}

func assertIDs(t *testing.T, s set, want ...string) {
	t.Helper()
	var got []string
	for _, d := range s.list() {
		got = append(got, d.ID)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("devices = %v, want %v", got, want)
	}
}
