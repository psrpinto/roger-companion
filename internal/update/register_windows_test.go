package update

import (
	"testing"

	"golang.org/x/sys/windows/registry"
)

func TestRecordVersion(t *testing.T) {
	key := `Software\` + t.Name()
	dir := t.TempDir()

	// Without an uninstall entry, there's nothing to record.
	if err := recordVersion(key, dir, "0.0.2"); err != nil {
		t.Fatal(err)
	}

	k, _, err := registry.CreateKey(registry.CURRENT_USER, key, registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		k.Close()
		_ = registry.DeleteKey(registry.CURRENT_USER, key)
	})
	if err := k.SetStringValue("InstallLocation", dir); err != nil {
		t.Fatal(err)
	}
	if err := k.SetStringValue("DisplayVersion", "0.0.1"); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name, dir, want string
	}{
		{"another copy", t.TempDir(), "0.0.1"},
		{"installed copy", dir, "0.0.2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := recordVersion(key, tt.dir, "0.0.2"); err != nil {
				t.Fatal(err)
			}
			got, _, err := k.GetStringValue("DisplayVersion")
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("DisplayVersion = %q, want %q", got, tt.want)
			}
		})
	}
}
