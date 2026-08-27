package bits

import (
	"crypto/sha3"
	"fmt"
	"hash"
	"io"
	"strings"
)

// Hash creates a hash via `hasher` from a string
func Hash(str string, hasher hash.Hash) (string, error) {
	return HashFromReader(strings.NewReader(str), hasher)
}

// HashFromReader creates a hash via `hasher` from any io.Reader
func HashFromReader(r io.Reader, hasher hash.Hash) (string, error) {
	hasher.Reset()
	_, err := io.Copy(hasher, r)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", hasher.Sum(nil)), nil
}

// HashSha3 creates a sha3_256 hash from a string
func HashSha3(str string) (string, error) {
	return Hash(str, sha3.New256())
}
