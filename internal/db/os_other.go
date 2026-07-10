//go:build !unix

package db

import "os"

// createFileSync opens or creates a file. On Windows the OS guarantees that
// a newly created file's directory entry is durable without an explicit
// directory fsync, so we skip it. See os_unix.go for the Unix counterpart.
func createFileSync(file string) (*os.File, error) {
	return os.OpenFile(file, os.O_RDWR|os.O_CREATE, 0o644)
}
