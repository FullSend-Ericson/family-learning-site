// Copyright (c) 2026 Ericson Gu
// This program is licensed under the GNU Affero General Public License v3.0 (AGPL-3.0), see LICENSE.

package main

// scrypt (RFC 7914), same parameters as Node's crypto.scryptSync defaults (N=16384, r=8, p=1),
// so existing PIN hashes in data/users.json keep working. Structure follows golang.org/x/crypto/scrypt,
// Copyright 2012 The Go Authors, BSD 3-Clause License: LICENSES/BSD-3-Clause-Go.txt.

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/binary"
	"math/bits"
)

func salsaXOR(tmp *[16]uint32, in, out []uint32) {
	var w, x [16]uint32
	for i := 0; i < 16; i++ {
		w[i] = tmp[i] ^ in[i]
	}
	x = w
	qr := func(a, b, c, d int) {
		x[b] ^= bits.RotateLeft32(x[a]+x[d], 7)
		x[c] ^= bits.RotateLeft32(x[b]+x[a], 9)
		x[d] ^= bits.RotateLeft32(x[c]+x[b], 13)
		x[a] ^= bits.RotateLeft32(x[d]+x[c], 18)
	}
	for i := 0; i < 8; i += 2 {
		qr(0, 4, 8, 12)
		qr(5, 9, 13, 1)
		qr(10, 14, 2, 6)
		qr(15, 3, 7, 11)
		qr(0, 1, 2, 3)
		qr(5, 6, 7, 4)
		qr(10, 11, 8, 9)
		qr(15, 12, 13, 14)
	}
	for i := 0; i < 16; i++ {
		x[i] += w[i]
		out[i] = x[i]
		tmp[i] = x[i]
	}
}

func blockMix(tmp *[16]uint32, in, out []uint32, r int) {
	copy(tmp[:], in[(2*r-1)*16:(2*r-1)*16+16])
	for i := 0; i < 2*r; i += 2 {
		salsaXOR(tmp, in[i*16:], out[i*8:])
		salsaXOR(tmp, in[i*16+16:], out[i*8+r*16:])
	}
}

func smix(b []byte, r, N int, v, xy []uint32) {
	var tmp [16]uint32
	R := 32 * r
	x, y := xy[:R], xy[R:]
	for i := 0; i < R; i++ {
		x[i] = binary.LittleEndian.Uint32(b[i*4:])
	}
	for i := 0; i < N; i += 2 {
		copy(v[i*R:], x)
		blockMix(&tmp, x, y, r)
		copy(v[(i+1)*R:], y)
		blockMix(&tmp, y, x, r)
	}
	integer := func(s []uint32) int {
		j := (2*r - 1) * 16
		return int((uint64(s[j]) | uint64(s[j+1])<<32) & uint64(N-1))
	}
	for i := 0; i < N; i += 2 {
		j := integer(x)
		for k, w := range v[j*R : j*R+R] {
			x[k] ^= w
		}
		blockMix(&tmp, x, y, r)
		j = integer(y)
		for k, w := range v[j*R : j*R+R] {
			y[k] ^= w
		}
		blockMix(&tmp, y, x, r)
	}
	for i := 0; i < R; i++ {
		binary.LittleEndian.PutUint32(b[i*4:], x[i])
	}
}

func scryptKey(password string, salt []byte, N, r, p, keyLen int) []byte {
	B, err := pbkdf2.Key(sha256.New, password, salt, 1, p*128*r)
	if err != nil {
		panic(err)
	}
	xy := make([]uint32, 64*r)
	v := make([]uint32, 32*N*r)
	for i := 0; i < p; i++ {
		smix(B[i*128*r:], r, N, v, xy)
	}
	k, err := pbkdf2.Key(sha256.New, password, B, 1, keyLen)
	if err != nil {
		panic(err)
	}
	return k
}
