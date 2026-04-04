// Package storage is a flat file key/value store with optional value expirations.
package storage

import (
	"crypto/sha512"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/atomicptr/bits"
)

// LogOnCloseErrorFunc is the function called when a deferred Close returns an error.
var LogOnCloseErrorFunc = bits.LogOnCloseError

var storagePath = ""

// Setup initialises the storage package to use the given directory path.
func Setup(path string) error {
	p, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("could not abs path: %w", err)
	}

	err = os.MkdirAll(p, bits.DirPerm)
	if err != nil {
		return fmt.Errorf("could not setup storage because: %w", err)
	}

	storagePath = p

	return nil
}

func itemPath(name string) string {
	h := sha512.Sum512_256([]byte(name))
	n := fmt.Sprintf("%x", h)
	return filepath.Join(storagePath, n)
}

func expirationPath(name string) string {
	return fmt.Sprintf("%s.expiration_date", itemPath(name))
}

func isExpired(name string) (bool, error) {
	p := itemPath(name)

	// doesnt exist is the same as being expired
	if !bits.PathExists(p) {
		return true, nil
	}

	ep := expirationPath(name)

	// if the expiration date path doesn't exist it won't expire and therefore isn't expired
	if !bits.PathExists(ep) {
		return false, nil
	}

	expirationDate, err := load[time.Time](ep)
	if err != nil {
		return false, fmt.Errorf("could not load file `%s`: %w", ep, err)
	}

	return time.Now().After(expirationDate), nil
}

// Get retrieves and deserialises the value stored under name as type T.
func Get[T any](name string) (T, error) {
	var zero T

	if storagePath == "" {
		return zero, fmt.Errorf("storage isn't set up yet, did you call storage.Setup(path)?")
	}

	expired, err := isExpired(name)
	if err != nil {
		return zero, fmt.Errorf("could not check for expiration: %w", err)
	}

	if expired {
		return zero, fmt.Errorf("value has been expired or doesn't exist, if you wanted to check for existence use storage.Has(path)")
	}

	return load[T](itemPath(name))
}

// Has reports whether name exists and has not expired.
func Has(name string) bool {
	if storagePath == "" {
		return false
	}

	expired, err := isExpired(name)
	if err != nil {
		return false // it error'd might as well not exist
	}

	return !expired
}

// Set persists value under name, clearing any prior expiration date.
func Set[T any](name string, value T) error {
	if storagePath == "" {
		return fmt.Errorf("storage isn't set up yet, did you call storage.Setup(path)?")
	}

	// if has an expiration date, delete it
	ep := expirationPath(name)
	if bits.PathExists(ep) {
		err := os.Remove(ep)
		if err != nil {
			return fmt.Errorf("could not delete file `%s`: %w", ep, err)
		}
	}

	return persist(itemPath(name), value)
}

// SetWithExpiration persists value under name and expires it after duration.
func SetWithExpiration[T any](name string, value T, duration time.Duration) error {
	if storagePath == "" {
		return fmt.Errorf("storage isn't set up yet, did you call storage.Setup(path)?")
	}

	ep := expirationPath(name)
	err := persist(ep, time.Now().Add(duration))
	if err != nil {
		return err
	}

	return persist(itemPath(name), value)
}

// Remove deletes the value and expiration date stored under name.
func Remove(name string) error {
	if storagePath == "" {
		return nil
	}

	p := itemPath(name)
	if bits.PathExists(p) {
		err := os.Remove(p)
		if err != nil {
			return fmt.Errorf("could not remove file `%s`: %w", p, err)
		}
	}

	ep := expirationPath(name)
	if bits.PathExists(ep) {
		err := os.Remove(ep)
		if err != nil {
			return fmt.Errorf("could not remove file `%s`: %w", ep, err)
		}
	}

	return nil
}
