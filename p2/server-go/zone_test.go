// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

import "time"

// The expected days and hours of the tests are in UTC, whatever the clock of this computer says.
func init() { homeZone = time.UTC }
