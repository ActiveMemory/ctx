//   /    ctx:                         https://ctx.ist
// ,'`./    do you remember?
// `.,'\
//   \    Copyright 2026-present Context contributors.
//                 SPDX-License-Identifier: Apache-2.0

package confirm

import (
	"bufio"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ActiveMemory/ctx/internal/config/cli"
	"github.com/ActiveMemory/ctx/internal/config/token"
	errFs "github.com/ActiveMemory/ctx/internal/err/fs"
	"github.com/ActiveMemory/ctx/internal/i18n"
)

// Yes reads one y/N answer from the command's input stream.
//
// The first call wraps the stream in a bufio.Reader and installs
// it with cmd.SetIn, so every later prompt of the run reads from
// the same buffer. A new bufio.Reader per prompt reads ahead and
// drops the answers piped in for the prompts that follow.
//
// Parameters:
//   - cmd: Cobra command whose input stream carries the answer
//
// Returns:
//   - bool: True if the answer is "y" or "yes" (case-insensitive)
//   - error: Non-nil if reading the answer fails
func Yes(cmd *cobra.Command) (bool, error) {
	reader, shared := cmd.InOrStdin().(*bufio.Reader)
	if !shared {
		reader = bufio.NewReader(cmd.InOrStdin())
		cmd.SetIn(reader)
	}
	response, readErr := reader.ReadString(token.NewlineLF[0])
	if readErr != nil {
		return false, errFs.ReadInput(readErr)
	}
	response = strings.TrimSpace(i18n.Fold(response))
	return response == cli.ConfirmShort || response == cli.ConfirmLong, nil
}
