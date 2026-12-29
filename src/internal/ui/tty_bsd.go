// Copyright 2026 Mai Nhut Tan
// SPDX-License-Identifier: Apache-2.0

//go:build darwin || freebsd || netbsd || openbsd || dragonfly

package ui

import (
	"os"
	"syscall"
	"unsafe"
)

// isTerminal asks the system for the terminal settings. A file, a pipe and /dev/null have none.
func isTerminal(f *os.File) bool {
	var settings syscall.Termios
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), syscall.TIOCGETA, uintptr(unsafe.Pointer(&settings)))
	return errno == 0
}

// enableANSI has nothing to switch on: a Unix terminal reads escape codes.
func enableANSI(*os.File) bool { return true }
