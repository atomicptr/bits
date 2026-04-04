package bits

import (
	"fmt"
	"io"
	"log"
	"log/slog"
)

// LogOnCloseError logs an error using "log" if `closer` couldn't close
func LogOnCloseError(closer io.Closer) {
	err := closer.Close()
	if err != nil {
		log.Printf("error occurred on close: %v\n", err)
	}
}

// SlogOnCloseError logs an error using "log/slog" if `closer` couldn't close
func SlogOnCloseError(closer io.Closer) {
	err := closer.Close()
	if err != nil {
		slog.Error("error occurred on close", "err", err)
	}
}

// PanicOnCloseError panics if `closer` couldn't close
func PanicOnCloseError(closer io.Closer) {
	err := closer.Close()
	if err != nil {
		panic(fmt.Sprintf("error occurred on close: %v", err))
	}
}
