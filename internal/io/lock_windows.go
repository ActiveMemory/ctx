//go:build windows

//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package io

import (
	"errors"
	"os"
	"syscall"

	cfgIo "github.com/ActiveMemory/ctx/internal/config/io"
)

// tryLock opens path with no sharing, so no other handle can open
// the file until this one is closed or its process exits.
//
// Parameters:
//   - path: validated lock file path
//   - _: permission bits; unused because Windows has no mode bits
//
// Returns:
//   - *os.File: the held lock; nil unless acquired
//   - bool: true when the lock was acquired
//   - error: non-nil on open failure
func tryLock(path string, _ os.FileMode) (*os.File, bool, error) {
	name, nameErr := syscall.UTF16PtrFromString(path)
	if nameErr != nil {
		return nil, false, nameErr
	}
	h, openErr := syscall.CreateFile(
		name,
		syscall.GENERIC_READ|syscall.GENERIC_WRITE,
		0, // share mode: none
		nil,
		syscall.OPEN_ALWAYS,
		syscall.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if openErr == nil {
		return os.NewFile(uintptr(h), path), true, nil
	}
	if errors.Is(openErr, syscall.Errno(cfgIo.ErrnoSharingViolation)) {
		return nil, false, nil
	}
	return nil, false, openErr
}
