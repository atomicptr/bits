package bits

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strings"
)

func assert(callerSkip int, condition bool, message string, args ...any) {
	if condition {
		return
	}

	indent := "    "

	fmt.Fprintf(os.Stderr, "---- ASSERTION FAILED ----\n")

	fmt.Fprintf(os.Stderr, "%sMessage:      %s\n", indent, message)

	for i, arg := range args {
		fmt.Fprintf(os.Stderr, "%sArg #%d: %v\n", strings.Repeat(indent, 2), i, arg)
	}

	_, file, line, ok := runtime.Caller(callerSkip + 1)
	if ok {
		fmt.Fprintf(os.Stderr, "%sLocation:     %s:%d\n", indent, file, line)
	}

	fmt.Fprintf(os.Stderr, "%sStack Trace:\n", indent)

	trace := debug.Stack()
	scanner := bufio.NewScanner(bytes.NewBuffer(trace))

	for scanner.Scan() {
		fmt.Fprintf(os.Stderr, "%s%s\n", strings.Repeat(indent, 2), string(scanner.Bytes()))
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintf(os.Stderr, "%serror parsing stacktrace: %v\n", indent, err)
	}

	fmt.Fprintf(os.Stderr, "--------------------------\n")
	panic("assertion failed")
}

// Assert checks a condition and crashes with debug informations on failure
func Assert(condition bool, message string, args ...any) {
	assert(1, condition, message, args...)
}

// AssertNoError checks if there was no error and crashes with debug informations on failure
func AssertNoError(err error, message string, args ...any) {
	assert(2, err == nil, message, args...)
}
