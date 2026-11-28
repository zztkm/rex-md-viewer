package main

import (
	"os"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/term"
)

// Console dimensions are reported in cells, not pixels. Do not hit-test
// pixel mouse coordinates against guessed dimensions.
const terminalLinks = false

func prepareTerminal(in, out *os.File) (func(), error) {
	h := windows.Handle(out.Fd())
	var mode uint32
	if err := windows.GetConsoleMode(h, &mode); err != nil {
		return nil, err
	}
	if err := windows.SetConsoleMode(h, mode|windows.ENABLE_PROCESSED_OUTPUT|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING|windows.DISABLE_NEWLINE_AUTO_RETURN); err != nil {
		return nil, err
	}
	old, err := term.MakeRaw(int(in.Fd()))
	if err != nil {
		_ = windows.SetConsoleMode(h, mode)
		return nil, err
	}
	return func() {
		_ = term.Restore(int(in.Fd()), old)
		_ = windows.SetConsoleMode(h, mode)
	}, nil
}

func terminalDimensions(fd int) (terminalSize, error) {
	cols, rows, err := term.GetSize(fd)
	return terminalSize{cols: cols, rows: rows}, err
}

// Keep at most one read outstanding across polling timeouts. Starting reads
// on demand means a decoded quit never leaves a read competing with the shell.
func terminalInput(in *os.File, decoder *inputDecoder) func(int) ([]inputEvent, error) {
	type result struct {
		data []byte
		err  error
	}
	results := make(chan result, 1)
	pending := false
	return func(timeout int) ([]inputEvent, error) {
		if !pending {
			pending = true
			go func() {
				var buf [4096]byte
				n, err := in.Read(buf[:])
				results <- result{buf[:n], err}
			}()
		}
		select {
		case r := <-results:
			pending = false
			return decoder.feed(r.data), r.err
		case <-time.After(time.Duration(timeout) * time.Millisecond):
			return nil, nil
		}
	}
}
