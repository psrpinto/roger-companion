package files

import (
	"slices"
	"testing"
)

func TestParseDrives(t *testing.T) {
	table := `/dev/root / ext4 ro,relatime 0 0
tmpfs /media tmpfs rw,nosuid,nodev 0 0
/dev/root /media/acvs-content ext4 ro,relatime 0 0
/dev/mmcblk0p7 /media/acvs-synths ext4 ro,relatime 0 0
/dev/mmcblk0p8 /media/az01-internal ext4 rw,relatime 0 0
/dev/mmcblk1p1 /media/az01-internal-sd ext4 rw,relatime 0 0
/dev/mmcblk1p1 /sdcard ext4 rw,relatime 0 0
/dev/sdb1 /media/my\040samples exfat rw,nosuid,nodev,noexec 0 0
/dev/sda1 /media/BACKUP vfat rw,nosuid,nodev,noexec 0 0
/dev/sda1 /media/BACKUP vfat rw,nosuid,nodev,noexec 0 0
/dev/sdc1 /media/BACKUP/nested vfat rw 0 0
`
	want := []Drive{{"BACKUP", "/media/BACKUP"}, {"my samples", "/media/my samples"}}
	if got := parseDrives(table); !slices.Equal(got, want) {
		t.Errorf("parseDrives = %v, want %v", got, want)
	}
}
