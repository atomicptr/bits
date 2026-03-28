package bits

import (
	"errors"
	"testing"
)

func TestAssertSuccess(_ *testing.T) {
	Assert(true, "this should pass")
}

func TestAssertFailure(t *testing.T) {
	defer func() {
		_ = recover()
	}()

	Assert(false, "this should fail")

	t.Error("did not panic")
}

func TestAssertOnErrorSuccess(_ *testing.T) {
	AssertNoError(nil, "this should pass")
}

func TestAssertOnErrorFailure(t *testing.T) {
	defer func() {
		_ = recover()
	}()

	AssertNoError(errors.New("an error occurred"), "this should fail")

	t.Error("did not panic")
}
