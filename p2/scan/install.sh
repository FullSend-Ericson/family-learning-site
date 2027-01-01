#!/bin/bash
# Copyright (c) 2026 Ericson Gu
# This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
# Installs the tools for reading scans. Guide: docs/SCAN.md
#   p2/scan/install.sh            everything this computer can run
#   p2/scan/install.sh basic      without LightOnOCR and Whisper
#   p2/scan/install.sh lighton    only LightOnOCR
# Only official sources: pypi.org, huggingface.co (the accounts of the makers), Homebrew for llama.cpp and ffmpeg. It asks before it downloads, and can be started again at any time: what is there is skipped.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"; S="${SCAN_HOME:-$HOME/.family-learning-scan}"; WHAT="${1:-all}"
export HF_HOME="$S/models" PATH="$HOME/.local/bin:/opt/homebrew/bin:$PATH"
LIGHT="lightonai/LightOnOCR-3-0.8B"; LIGHT_REV="36d8636925327c671bd8e479c517a004f7566bd9"
WHISPER="mlx-community/whisper-large-v3-turbo"; WHISPER_REV="a4aaeec0636e6fef84abdcbe3544cb2bf7e9f6fb"
stop() { printf '\nSTOP: %s\n' "$*" >&2; exit 1; }
case "$WHAT" in all|basic|lighton) ;; *) stop "unknown: $WHAT (all, basic or lighton)";; esac
MAC=0; [ "$(uname -s)" = Darwin ] && [ "$(uname -m)" = arm64 ] && MAC=1
[ $MAC = 1 ] || echo "Not a Mac with Apple silicon: only the text of the PDF and Surya are installed, without Apple Vision, LightOnOCR and Whisper. This was never tried."
[ $MAC = 1 ] || [ "$WHAT" != lighton ] || stop "LightOnOCR runs here only on a Mac with Apple silicon."
command -v uv >/dev/null || stop "uv is missing. Mac: brew install uv   others: https://docs.astral.sh/uv/getting-started/installation/"
command -v llama-server >/dev/null || [ "$WHAT" = lighton ] || stop "llama.cpp is missing (Surya needs it). Mac: brew install llama.cpp   others: https://github.com/ggml-org/llama.cpp"
[ $MAC = 0 ] || [ "$WHAT" != all ] || command -v ffmpeg >/dev/null || stop "ffmpeg is missing (Whisper needs it): brew install ffmpeg"
FREE=$(df -Pk "$HOME" | awk 'NR==2{print int($4/1048576)}'); [ "$FREE" -ge 15 ] || stop "15 GB of free space are needed, there are $FREE GB."
printf 'The tools and models are several GB and go into %s\nThe makers keep their own licences (docs/SCAN.md, section 9).\nDownload now? y = yes: ' "$S"
read -r A; [ "$A" = y ] || stop "nothing was installed."
mkdir -p "$S"
if [ "$WHAT" != lighton ]; then
  [ -x "$S/env/bin/python" ] || uv venv --python 3.12 "$S/env"
  uv pip install --python "$S/env/bin/python" -r "$HERE/requirements.txt"
  if [ $MAC = 1 ] && [ "$WHAT" = all ]; then "$S/env/bin/python" -c "import sys; from huggingface_hub import snapshot_download as d; d(sys.argv[1], revision=sys.argv[2])" "$WHISPER" "$WHISPER_REV"; fi
fi
if [ $MAC = 1 ] && [ "$WHAT" != basic ]; then
  mkdir -p "$S/lighton"; [ -x "$S/lighton/env/bin/python" ] || uv venv --python 3.12 "$S/lighton/env"
  uv pip install --python "$S/lighton/env/bin/python" -r "$HERE/requirements-lighton.txt"
  if [ ! -f "$S/lighton/model/READY" ]; then
    "$S/lighton/env/bin/python" -c "import sys; from huggingface_hub import snapshot_download as d; d(sys.argv[1], revision=sys.argv[2], local_dir=sys.argv[3])" "$LIGHT" "$LIGHT_REV" "$S/lighton/model"
    echo "$LIGHT_REV" > "$S/lighton/model/READY"
  fi
fi
if [ "$WHAT" != lighton ]; then echo; echo "Now every tool reads a page made here (the first time Surya downloads its model):"; "$HERE/scan.sh" check; fi
