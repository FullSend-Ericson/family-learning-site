#!/bin/sh
# Copyright (c) 2026 Ericson Gu
# This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
# Runs scan.py with the tools that install.sh installed: p2/scan/scan.sh read my.pdf ...   Guide: docs/SCAN.md
S="${SCAN_HOME:-$HOME/.family-learning-scan}"
[ -x "$S/env/bin/python" ] || { echo "Not installed yet: p2/scan/install.sh"; exit 1; }
export HF_HOME="$S/models" PATH="/opt/homebrew/bin:$PATH"
exec "$S/env/bin/python" "$(cd "$(dirname "$0")" && pwd)/scan.py" "$@"
