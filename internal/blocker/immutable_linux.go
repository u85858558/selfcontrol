//go:build linux

package blocker

import (
	"os"

	"golang.org/x/sys/unix"
)

// FS_IMMUTABLE_FL from <linux/fs.h>; not exported by golang.org/x/sys/unix.
const fsImmutableFL = 0x00000010

// SetImmutable sets or clears FS_IMMUTABLE_FL (`chattr +i`/`-i`). Requires
// CAP_LINUX_IMMUTABLE; some filesystems (tmpfs) don't support it, which the
// caller must tolerate.
func SetImmutable(path string, immutable bool) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	attr, err := unix.IoctlGetInt(int(f.Fd()), unix.FS_IOC_GETFLAGS)
	if err != nil {
		return err
	}
	if immutable {
		attr |= fsImmutableFL
	} else {
		attr &^= fsImmutableFL
	}
	return unix.IoctlSetPointerInt(int(f.Fd()), unix.FS_IOC_SETFLAGS, attr)
}
