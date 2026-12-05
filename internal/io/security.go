//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package io

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	cfgFile "github.com/ActiveMemory/ctx/internal/config/file"
	cfgFs "github.com/ActiveMemory/ctx/internal/config/fs"
	cfgToken "github.com/ActiveMemory/ctx/internal/config/token"
	cfgWarn "github.com/ActiveMemory/ctx/internal/config/warn"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	errHTTP "github.com/ActiveMemory/ctx/internal/err/http"
	logWarn "github.com/ActiveMemory/ctx/internal/log/warn"
)

// SafeReadFile resolves filename within baseDir, verifies the result
// stays within the base directory boundary, and reads the file content.
//
// Unlike [SafeReadUserFile], this function enforces containment: the
// resolved path must remain under baseDir. Use it when the path is
// constructed from a trusted base and a filename component.
//
// Parameters:
//   - baseDir: trusted root directory
//   - filename: file name (or relative path) to join and validate
//
// Returns:
//   - []byte: file content
//   - error: non-nil if resolution fails, path escapes baseDir, or read fails
func SafeReadFile(baseDir, filename string) ([]byte, error) {
	absBase, absErr := filepath.Abs(baseDir)
	if absErr != nil {
		return nil, errFs.ResolveBase(absErr)
	}

	safe := filepath.Join(absBase, filepath.Base(filename))

	if !strings.HasPrefix(safe, absBase+string(os.PathSeparator)) {
		return nil, errFs.PathEscapesBase(filename)
	}

	data, readErr := os.ReadFile(safe) //nolint:gosec
	// validated by the boundary check above
	if readErr != nil {
		return nil, readErr
	}

	return data, nil
}

// SafeOpenUserFile opens a file for reading after cleaning the path
// and rejecting system directory prefixes.
//
// Parameters:
//   - path: file path to open
//
// Returns:
//   - *os.File: open file handle (caller must close)
//   - error: non-nil on validation or open failure
func SafeOpenUserFile(path string) (*os.File, error) {
	clean, validateErr := cleanAndValidate(path)
	if validateErr != nil {
		return nil, validateErr
	}
	return os.Open(clean) //nolint:gosec // validated by cleanAndValidate
}

// SafeReadUserFile reads a file after cleaning the path and rejecting
// system directory prefixes.
//
// Parameters:
//   - path: file path to read
//
// Returns:
//   - []byte: file content
//   - error: non-nil on validation or read failure
func SafeReadUserFile(path string) ([]byte, error) {
	clean, validateErr := cleanAndValidate(path)
	if validateErr != nil {
		return nil, validateErr
	}
	return os.ReadFile(clean) //nolint:gosec // validated by cleanAndValidate
}

// SafeAppendFile opens a file for appending after cleaning the path
// and rejecting system directory prefixes. Creates the file if it does
// not exist.
//
// Parameters:
//   - path: file path to open
//   - perm: file permission bits used when creating the file
//
// Returns:
//   - *os.File: open file handle in append mode (caller must close)
//   - error: non-nil on validation or open failure
func SafeAppendFile(path string, perm os.FileMode) (*os.File, error) {
	clean, validateErr := cleanAndValidate(path)
	if validateErr != nil {
		return nil, validateErr
	}
	//nolint:gosec // validated by cleanAndValidate
	return os.OpenFile(clean, os.O_APPEND|os.O_CREATE|os.O_WRONLY, perm)
}

// SafeCreateFile creates a new file for writing after cleaning the path
// and rejecting system directory prefixes. If the file already exists it
// is truncated.
//
// Parameters:
//   - path: file path to create
//   - perm: file permission bits
//
// Returns:
//   - *os.File: open file handle (caller must close)
//   - error: non-nil on validation or create failure
func SafeCreateFile(path string, perm os.FileMode) (*os.File, error) {
	clean, validateErr := cleanAndValidate(path)
	if validateErr != nil {
		return nil, validateErr
	}
	//nolint:gosec // validated by cleanAndValidate
	return os.OpenFile(clean, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, perm)
}

// SafeLockFile takes an exclusive, non-blocking OS lock on path,
// creating the file if needed: flock on Unix, an open with no
// sharing on Windows. The OS drops the lock when the holder closes
// the file or exits, so a killed process never leaves a stale lock.
// The file itself stays on disk.
//
// Parameters:
//   - path: lock file path
//   - perm: file permission bits used when the file is created
//
// Returns:
//   - *os.File: the held lock, released by SafeReleaseLock; nil unless
//     acquired
//   - bool: true when this call acquired the lock, false when
//     another holder has it
//   - error: non-nil on validation, open, or lock failure
func SafeLockFile(path string, perm os.FileMode) (*os.File, bool, error) {
	clean, validateErr := cleanAndValidate(path)
	if validateErr != nil {
		return nil, false, validateErr
	}
	return tryLock(clean, perm)
}

// SafeReleaseLock releases a lock taken by SafeLockFile. It closes the
// file and keeps it on disk: removing it would let two processes
// lock different files at the same path.
//
// Parameters:
//   - lock: the file SafeLockFile returned
//
// Returns:
//   - error: non-nil when closing the file fails
func SafeReleaseLock(lock *os.File) error {
	return lock.Close()
}

// SafeTryLock attempts to acquire an exclusive lock by atomically
// creating the lock file with O_CREATE|O_EXCL. It returns acquired=true
// when this process created the file (now holds the lock), and
// acquired=false with a nil error when the file already exists (another
// holder). The handle is closed before returning; the lock is held by
// the file's existence until SafeUnlock removes it.
//
// Parameters:
//   - path: lock file path
//   - perm: file permission bits
//
// Returns:
//   - bool: true when this call acquired the lock
//   - error: non-nil on validation or a non-exist open failure
func SafeTryLock(path string, perm os.FileMode) (bool, error) {
	clean, validateErr := cleanAndValidate(path)
	if validateErr != nil {
		return false, validateErr
	}
	//nolint:gosec // validated by cleanAndValidate
	f, openErr := os.OpenFile(
		clean, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm,
	)
	if openErr != nil {
		if os.IsExist(openErr) {
			return false, nil
		}
		return false, openErr
	}
	return true, f.Close()
}

// SafeUnlock releases a lock acquired by SafeTryLock by removing the
// lock file. A missing lock file is not an error.
//
// Parameters:
//   - path: lock file path
//
// Returns:
//   - error: non-nil on validation or a non-exist remove failure
func SafeUnlock(path string) error {
	clean, validateErr := cleanAndValidate(path)
	if validateErr != nil {
		return validateErr
	}
	if rmErr := os.Remove(clean); rmErr != nil && !os.IsNotExist(rmErr) {
		return rmErr
	}
	return nil
}

// SafeTryLockStale is SafeTryLock for a lock whose holder can be
// killed before SafeUnlock runs: a lock file older than staleAge is
// removed first, so the caller takes it over. Two callers that find
// the same stale file at the same moment can both acquire it.
//
// Parameters:
//   - path: lock file path
//   - perm: file permission bits
//   - staleAge: age past which an existing lock file is stale
//
// Returns:
//   - bool: true when this call acquired the lock
//   - error: non-nil on validation, a failed stale-lock removal, or a
//     non-exist open failure
func SafeTryLockStale(
	path string, perm os.FileMode, staleAge time.Duration,
) (bool, error) {
	clean, validateErr := cleanAndValidate(path)
	if validateErr != nil {
		return false, validateErr
	}
	info, statErr := os.Stat(clean)
	if statErr == nil && time.Since(info.ModTime()) > staleAge {
		if unlockErr := SafeUnlock(clean); unlockErr != nil {
			return false, unlockErr
		}
	}
	return SafeTryLock(clean, perm)
}

// SafeMkdirAll creates a directory tree after cleaning the path and
// rejecting system directory prefixes.
//
// Parameters:
//   - path: directory path to create
//   - perm: directory permission bits
//
// Returns:
//   - error: non-nil on validation or mkdir failure
func SafeMkdirAll(path string, perm os.FileMode) error {
	clean, validateErr := cleanAndValidate(path)
	if validateErr != nil {
		return validateErr
	}
	return os.MkdirAll(clean, perm)
}

// SafeWriteFile writes data to a file after cleaning the path and
// rejecting system directory prefixes.
//
// Parameters:
//   - path: file path to write
//   - data: content to write
//   - perm: file permission bits
//
// Returns:
//   - error: non-nil on validation or write failure
func SafeWriteFile(path string, data []byte, perm os.FileMode) error {
	clean, validateErr := cleanAndValidate(path)
	if validateErr != nil {
		return validateErr
	}
	//nolint:gosec // validated by cleanAndValidate
	return os.WriteFile(clean, data, perm)
}

// SafeWriteNewFile writes data to a file that must not exist yet,
// after cleaning the path and rejecting system directory prefixes.
// It never truncates an existing file: when path exists it returns
// an error matching fs.ErrExist and leaves that file untouched.
//
// Parameters:
//   - path: file path to create
//   - data: content to write
//   - perm: file permission bits
//
// Returns:
//   - error: non-nil on validation, create (including an existing
//     file) or write failure
func SafeWriteNewFile(path string, data []byte, perm os.FileMode) error {
	clean, validateErr := cleanAndValidate(path)
	if validateErr != nil {
		return validateErr
	}
	//nolint:gosec // validated by cleanAndValidate
	f, openErr := os.OpenFile(
		clean, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm,
	)
	if openErr != nil {
		return openErr
	}
	_, writeErr := f.Write(data)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}

// SafeWriteFileAtomic writes data to a file via a same-directory
// temp file plus fsync plus rename, so readers and concurrent
// writers see either the previous content or the full new content,
// never a truncated or partially written file. Use this for
// merge-target config files (e.g. opencode.json, mcp-config.json)
// where a crash mid-write would leave the host tool with an empty
// or invalid config and force the user to re-register every server.
//
// Parameters:
//   - path: file path to write
//   - data: content to write
//   - perm: file permission bits
//
// Returns:
//   - error: non-nil on validation, write, sync, or rename failure
func SafeWriteFileAtomic(path string, data []byte, perm os.FileMode) error {
	clean, validateErr := cleanAndValidate(path)
	if validateErr != nil {
		return validateErr
	}
	dir := filepath.Dir(clean)
	base := filepath.Base(clean)
	pattern := cfgToken.Dot + base + cfgFile.TempSuffixPattern
	//nolint:gosec // dir is derived from validated clean
	tmp, createErr := os.CreateTemp(dir, pattern)
	if createErr != nil {
		return createErr
	}
	tmpPath := tmp.Name()
	// Best-effort cleanup. These discards sit on failure paths where
	// the operation already errored and the temp file is thrown away,
	// so a failed Close/Remove changes nothing the caller can act on.
	// The meaningful close is checked on the success path below.
	cleanup := func() { _ = os.Remove(tmpPath) }
	if _, writeErr := tmp.Write(data); writeErr != nil {
		_ = tmp.Close()
		cleanup()
		return writeErr
	}
	if syncErr := tmp.Sync(); syncErr != nil {
		_ = tmp.Close()
		cleanup()
		return syncErr
	}
	if closeErr := tmp.Close(); closeErr != nil {
		cleanup()
		return closeErr
	}
	if chmodErr := os.Chmod(tmpPath, perm); chmodErr != nil {
		cleanup()
		return chmodErr
	}
	if renameErr := os.Rename(tmpPath, clean); renameErr != nil {
		cleanup()
		return renameErr
	}
	return nil
}

// SafeStat returns file info after cleaning the path and rejecting
// system directory prefixes.
//
// Parameters:
//   - path: file path to stat
//
// Returns:
//   - os.FileInfo: file metadata on success
//   - error: non-nil on validation or stat failure
func SafeStat(path string) (os.FileInfo, error) {
	clean, validateErr := cleanAndValidate(path)
	if validateErr != nil {
		return nil, validateErr
	}
	return os.Stat(clean)
}

// ExistingPerm returns the permission bits of the file at path, or
// fallback when the file cannot be stat'ed (typically because it does
// not exist yet). Deployers that rewrite a user's config pass the
// result to SafeWriteFileAtomic, so a file the user made private
// keeps its mode and only a new file gets the deployer's default.
//
// Parameters:
//   - path: file to inspect
//   - fallback: permission bits for a file that does not exist
//
// Returns:
//   - os.FileMode: the existing permission bits, or fallback
func ExistingPerm(path string, fallback os.FileMode) os.FileMode {
	if info, statErr := SafeStat(path); statErr == nil {
		return info.Mode().Perm()
	}
	return fallback
}

// SafeRename renames src to dst after cleaning both paths and
// rejecting system directory prefixes.
//
// Parameters:
//   - src: source path
//   - dst: destination path
//
// Returns:
//   - error: non-nil on validation or rename failure
func SafeRename(src, dst string) error {
	cleanSrc, srcErr := cleanAndValidate(src)
	if srcErr != nil {
		return srcErr
	}
	cleanDst, dstErr := cleanAndValidate(dst)
	if dstErr != nil {
		return dstErr
	}
	return os.Rename(cleanSrc, cleanDst)
}

// TouchFile creates or updates an empty marker file. Best-effort:
// errors are silently ignored. Used for throttle markers and
// one-shot flags in state directories.
//
// Parameters:
//   - path: absolute file path to touch
func TouchFile(path string) {
	//nolint:gosec // state marker, path from internal code
	if writeErr := os.WriteFile(
		path, nil, cfgFs.PermSecret,
	); writeErr != nil {
		logWarn.Warn(cfgWarn.Write, path, writeErr)
	}
}

// maxRedirects caps the number of HTTP redirects the client will follow.
const maxRedirects = 3

// SafePost sends an HTTP POST with the given content type and body.
//
// Designed for static endpoint URLs that originate from trusted,
// user-configured sources (e.g., webhook URLs stored in AES-256-GCM
// encrypted storage). Centralizes gosec suppression so callers don't
// each need their own nolint pragma.
//
// Protections applied:
//   - Scheme validation: rejects everything except http and https,
//     preventing file://, gopher://, and other protocol smuggling.
//   - Redirect cap: follows at most 3 redirects (Go default is 10).
//     Limits open-redirect abuse where a trusted URL bounces to an
//     unintended destination.
//   - Caller-specified timeout: bounds total request duration
//     including redirects.
//
// Threats explicitly not mitigated (and why that is acceptable):
//   - SSRF to private IPs: the URL is a static, user-configured
//     endpoint (not attacker-controlled input). Blocking RFC 1918
//     ranges would break legitimate local webhook receivers.
//   - Response body size: callers are fire-and-forget (close body
//     immediately), so unbounded reads are not a concern.
//   - TLS certificate pinning: the endpoint is user-chosen; standard
//     system CA validation is appropriate.
//
// Parameters:
//   - rawURL: destination endpoint (trusted, user-configured origin)
//   - contentType: MIME type for the Content-Type header
//   - body: request payload
//   - timeout: per-request timeout (includes redirect hops)
//
// Returns:
//   - *http.Response: the HTTP response (caller must close Body)
//   - error: on scheme validation failure, redirect cap, or HTTP error
func SafePost(
	rawURL, contentType string, body []byte, timeout time.Duration,
) (*http.Response, error) {
	if schemeErr := validateHTTPScheme(rawURL); schemeErr != nil {
		return nil, schemeErr
	}

	client := &http.Client{
		Timeout: timeout,
		CheckRedirect: func(_ *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return errHTTP.TooManyRedirects()
			}
			return nil
		},
	}

	//nolint:gosec // URL originates from trusted, encrypted storage;
	// scheme validated above
	return client.Post(rawURL, contentType, bytes.NewReader(body))
}
