// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import (
	"os"
	"syscall"
)

// flush: fsync. Go asks a Mac for much more (F_FULLFSYNC, very slow); the Mac only runs tests, the NAS (Linux) gets the real one.
func flush(h *os.File) error { return syscall.Fsync(int(h.Fd())) }
