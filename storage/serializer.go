package storage

import (
	"encoding/gob"
	"fmt"
	"os"
	"path/filepath"

	"atomicptr.dev/bits"
)

func persist[T any](path string, data T) error {
	f, err := os.OpenFile(filepath.Clean(path), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, bits.FilePerm)
	if err != nil {
		return fmt.Errorf("could not open file `%s`: %w", path, err)
	}

	if err := gob.NewEncoder(f).Encode(data); err != nil {
		LogOnCloseErrorFunc(f)
		return fmt.Errorf("could not encode file `%s`: %w", path, err)
	}

	if err := f.Close(); err != nil {
		return fmt.Errorf("could not close file `%s`: %w", path, err)
	}

	return nil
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
	defer LogOnCloseErrorFunc(f)

	decoder := gob.NewDecoder(f)
	err = decoder.Decode(&res)
	if err != nil {
		return res, fmt.Errorf("could not decode file `%s`: %w", path, err)
	}

	return res, nil
}
