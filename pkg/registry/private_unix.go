//go:build linux || darwin

package registry

import (
	"os"
	"syscall"
)

func checkPrivate(path string, dir bool) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	stat := info.Sys().(*syscall.Stat_t)
	if int(stat.Uid) != os.Geteuid() || info.Mode().Perm()&0077 != 0 {
		return ErrUnsafePath
	}
	if dir && !info.IsDir() || !dir && (!info.Mode().IsRegular() || stat.Nlink != 1) {
		return ErrUnsafePath
	}
	return nil
}
