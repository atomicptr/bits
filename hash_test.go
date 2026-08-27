package bits

import (
	"crypto/sha3"
	"io"
	"os"
	"testing"
)

func TestHash(t *testing.T) {
	res, err := Hash("atomicptr.dev/bits", sha3.New256())
	if err != nil {
		t.Errorf("expected no error but got: %s", err)
		return
	}

	const expected = "f5bf6ad2156f5496159b86ebfbfc0b32585f45437b0153bf442b9556feecb4be"

	if res != expected {
		t.Errorf("sha3 hash of 'atomicptr.dev/bits' is invalid, expected %s but got: %s", expected, res)
	}
}

func TestHashFromReader(t *testing.T) {
	tmp, err := os.CreateTemp(os.TempDir(), "test-file")
	AssertNoError(err, "could not create temp dir")

	_, err = tmp.WriteString("Hello, World!")
	AssertNoError(err, "could not write to temp file %s", tmp.Name())

	_, err = tmp.Seek(0, io.SeekStart)
	AssertNoError(err, "could not return pointer to zero %s", tmp.Name())

	res, err := HashFromReader(tmp, sha3.New256())
	if err != nil {
		t.Errorf("expected no error but got: %s", err)
		return
	}

	const expected = "1af17a664e3fa8e419b8ba05c2a173169df76162a5a286e0c405b460d478f7ef"

	if res != expected {
		t.Errorf("sha3 hash of file '%s' is invalid, expected %s but got: %s", tmp.Name(), expected, res)
	}
}

func TestHashSha3(t *testing.T) {
	const str = "Hello World"

	res1, err := Hash(str, sha3.New256())
	if err != nil {
		t.Errorf("expected no error but got: %s", err)
		return
	}

	res2, err := HashSha3(str)
	if err != nil {
		t.Errorf("expected no error but got: %s", err)
		return
	}

	if res1 != res2 {
		t.Errorf("expected %s to be %s", res2, res1)
	}
}
