//go:build unix

package db

import (
	"os"
	"path"
	"syscall"
)

// createFileSync opens (or creates) a file and fsyncs its parent directory so
// the directory entry is durable after a crash. On Unix, writing the file
// alone isn't enough — the inode link in the directory must also be on disk.
func createFileSync(file string) (*os.File, error) {
	fp, err := os.OpenFile(file, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return nil, err
	}
	if err = syncDir(file); err != nil {
		_ = fp.Close()
		return nil, err
	}
	return fp, err
}

// syncDir opens the parent directory of file and calls fsync on it,
// ensuring the directory entry for the file is durable.
func syncDir(file string) error {
	flags := os.O_RDONLY | syscall.O_DIRECTORY
	dirfd, err := syscall.Open(path.Dir(file), flags, 0o644)
	if err != nil {
		return err
	}
	defer syscall.Close(dirfd)
	return syscall.Fsync(dirfd)
}
