package bits

import (
	"fmt"
	"io"
	"log"
	"log/slog"
)

// LogOnClose logs an error using "log" if `closer` couldn't close
func LogOnClose(closer io.Closer) {
	err := closer.Close()
	if err != nil {
		log.Printf("error occurred on close: %v\n", err)
	}
}

// SlogOnClose logs an error using "log/slog" if `closer` couldn't close
func SlogOnClose(closer io.Closer) {
	err := closer.Close()
	if err != nil {
		slog.Error("error occurred on close", "err", err)
	}
}

// PanicOnClose panics if `closer` couldn't close
func PanicOnClose(closer io.Closer) {
	err := closer.Close()
	if err != nil {
		panic(fmt.Sprintf("error occurred on close: %v", err))
	}
}
