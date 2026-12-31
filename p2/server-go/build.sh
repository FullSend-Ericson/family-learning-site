#!/bin/sh
# Copyright (c) 2026 Ericson Gu
# This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.
# Cross-compile the exam server for every platform (needs Go 1.24+). Output: ../bin/
cd "$(dirname "$0")"
for t in linux/amd64 linux/arm64 darwin/arm64 darwin/amd64 windows/amd64; do
  os=${t%/*}; arch=${t#*/}; ext=""; [ "$os" = windows ] && ext=.exe
  name=exam-server; [ "$t" != linux/amd64 ] && name=exam-server-$os-$arch
  GOOS=$os GOARCH=$arch CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o ../bin/$name$ext . && echo "built $name$ext"
done
