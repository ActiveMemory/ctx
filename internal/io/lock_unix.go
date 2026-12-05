//go:build !windows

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
)

// tryLock opens path and takes a non-blocking exclusive flock on it.
//
// Parameters:
//   - path: validated lock file path
//   - perm: file permission bits used when the file is created
//
// Returns:
//   - *os.File: the held lock; nil unless acquired
//   - bool: true when the lock was acquired
//   - error: non-nil on open or flock failure
func tryLock(path string, perm os.FileMode) (*os.File, bool, error) {
	//nolint:gosec // validated by cleanAndValidate in SafeLockFile
	f, openErr := os.OpenFile(path, os.O_CREATE|os.O_RDWR, perm)
	if openErr != nil {
		return nil, false, openErr
	}
	flockErr := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if flockErr == nil {
		return f, true, nil
	}
	closeErr := f.Close()
	if errors.Is(flockErr, syscall.EWOULDBLOCK) {
		return nil, false, closeErr
	}
	return nil, false, errors.Join(flockErr, closeErr)
}
