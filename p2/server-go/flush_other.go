// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

//go:build !darwin

package main

import "os"

// flush: the file is on the disk when this returns.
func flush(h *os.File) error { return h.Sync() }
