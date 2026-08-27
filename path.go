package bits

import (
	"os"
)

// DirPerm is a sensible default where only the owner has access to the directory.
const DirPerm = 0700

// FilePerm is a sensible default where only the owner has access to the file.
const FilePerm = 0600

// PathExists checks if the path exists, permission errors are treated as false
func PathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// PathIsDir checks if the path exists and is a directory, permission errors are treated as false
func PathIsDir(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

// Mkdir makes a new directory with 0700 permissions recursively
func Mkdir(path string) error {
	return os.MkdirAll(path, DirPerm)
}
