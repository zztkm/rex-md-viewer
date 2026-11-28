//go:build !windows

package main

import (
	"errors"
	"io"
	"os"

	"golang.org/x/sys/unix"
	"golang.org/x/term"
)

const terminalLinks = true

func prepareTerminal(in, _ *os.File) (func(), error) {
	fd := int(in.Fd())
	old, err := term.MakeRaw(fd)
	if err != nil {
		return nil, err
	}
	return func() { _ = term.Restore(fd, old) }, nil
}

func terminalDimensions(fd int) (terminalSize, error) {
	ws, err := unix.IoctlGetWinsize(fd, unix.TIOCGWINSZ)
	if err != nil {
		return terminalSize{}, err
	}
	return terminalSize{int(ws.Col), int(ws.Row), int(ws.Xpixel), int(ws.Ypixel)}, nil
}

func terminalInput(in *os.File, decoder *inputDecoder) func(int) ([]inputEvent, error) {
	return func(timeout int) ([]inputEvent, error) {
		return pollInput(int(in.Fd()), decoder, timeout)
	}
}

func pollInput(fd int, decoder *inputDecoder, timeout int) ([]inputEvent, error) {
	fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	_, err := unix.Poll(fds, timeout)
	if errors.Is(err, unix.EINTR) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if fds[0].Revents&(unix.POLLHUP|unix.POLLERR|unix.POLLNVAL) != 0 {
		return nil, io.EOF
	}
	if fds[0].Revents&unix.POLLIN == 0 {
		return nil, nil
	}
	buf := make([]byte, 4096)
	n, err := unix.Read(fd, buf)
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, io.EOF
	}
	return decoder.feed(buf[:n]), nil
}
