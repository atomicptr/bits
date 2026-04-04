package storage

import (
	"encoding/gob"
	"fmt"
	"os"
	"path/filepath"

	"github.com/atomicptr/bits"
)

func persist[T any](path string, data T) error {
	f, err := os.OpenFile(filepath.Clean(path), os.O_CREATE|os.O_RDWR, bits.FilePerm)
	if err != nil {
		return fmt.Errorf("could not open file `%s`: %w", path, err)
	}

	encoder := gob.NewEncoder(f)
	return encoder.Encode(data)
}

func load[T any](path string) (T, error) {
	var res T

	if !bits.PathExists(path) {
		return res, fmt.Errorf("path `%s` does not exist", path)
	}

	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return res, fmt.Errorf("could not open file `%s`: %w", path, err)
	}

	decoder := gob.NewDecoder(f)
	err = decoder.Decode(&res)
	if err != nil {
		return res, fmt.Errorf("could not decode file `%s`: %w", path, err)
	}

	return res, nil
}
