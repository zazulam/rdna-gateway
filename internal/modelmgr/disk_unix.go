//go:build !windows

package modelmgr

import "syscall"

// diskFree is the space an unprivileged user can still write where dir is.
func diskFree(dir string) (int64, error) {
	var s syscall.Statfs_t
	if err := syscall.Statfs(dir, &s); err != nil {
		return 0, err
	}
	return int64(s.Bavail) * int64(s.Bsize), nil
}
