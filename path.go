package bits

import (
	"os"
)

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
