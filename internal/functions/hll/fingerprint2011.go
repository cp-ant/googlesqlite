// Copyright (C) 2011 The Guava Authors
//
// Licensed under the Apache License, Version 2.0 (the "License"); you may not
// use this file except in compliance with the License. You may obtain a copy
// of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS, WITHOUT
// WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied. See the
// License for the specific language governing permissions and limitations
// under the License.

package hll

import (
	"encoding/binary"
	"math/bits"
)

const (
	k0 uint64 = 0xa5b85c5e198ed849
	k1 uint64 = 0x8d58ac26afe12e47
	k2 uint64 = 0xc47b6e9e3a970ed3
	k3 uint64 = 0xc6a4a7935bd1e995
)

// fingerprint2011 is the hash of the values of a sketch, a port of Guava's
// Hashing.fingerprint2011.
func fingerprint2011(b []byte) uint64 {
	var result uint64
	switch {
	case len(b) <= 32:
		result = murmurHash64WithSeed(b, k0^k1^k2)
	case len(b) <= 64:
		result = hashLength33To64(b)
	default:
		result = fullFingerprint(b)
	}
	u, v := k0, k0
	if len(b) >= 8 {
		u = load64(b, 0)
	}
	if len(b) >= 9 {
		v = load64(b, len(b)-8)
	}
	result = hash128to64(result+v, u)
	if result == 0 || result == 1 {
		return result - 2
	}
	return result
}

func load64(b []byte, off int) uint64 { return binary.LittleEndian.Uint64(b[off:]) }

func shiftMix(v uint64) uint64 { return v ^ v>>47 }

func hash128to64(high, low uint64) uint64 {
	a := (low ^ high) * k3
	a ^= a >> 47
	b := (high ^ a) * k3
	b ^= b >> 47
	return b * k3
}

func weakHashLength32WithSeeds(b []byte, off int, seedA, seedB uint64) (uint64, uint64) {
	part1, part2, part3, part4 := load64(b, off), load64(b, off+8), load64(b, off+16), load64(b, off+24)
	seedA += part1
	seedB = bits.RotateLeft64(seedB+seedA+part4, -51)
	c := seedA
	seedA += part2
	seedA += part3
	seedB += bits.RotateLeft64(seedA, -23)
	return seedA + part4, seedB + c
}

func fullFingerprint(b []byte) uint64 {
	n := len(b)
	x := load64(b, 0)
	y := load64(b, n-16) ^ k1
	z := load64(b, n-56) ^ k0
	v0, v1 := weakHashLength32WithSeeds(b, n-64, uint64(n), y)
	w0, w1 := weakHashLength32WithSeeds(b, n-32, uint64(n)*k1, k0)
	z += shiftMix(v1) * k1
	x = bits.RotateLeft64(z+x, -39) * k1
	y = bits.RotateLeft64(y, -33) * k1
	off := 0
	for rest := (n - 1) &^ 63; rest != 0; rest -= 64 {
		x = bits.RotateLeft64(x+y+v0+load64(b, off+16), -37) * k1
		y = bits.RotateLeft64(y+v1+load64(b, off+48), -42) * k1
		x ^= w1
		y ^= v0
		z = bits.RotateLeft64(z^w0, -33)
		v0, v1 = weakHashLength32WithSeeds(b, off, v1*k1, x+w0)
		w0, w1 = weakHashLength32WithSeeds(b, off+32, z+w1, y)
		x, z = z, x
		off += 64
	}
	return hash128to64(hash128to64(v0, w0)+shiftMix(y)*k1+z, hash128to64(v1, w1)+x)
}

func hashLength33To64(b []byte) uint64 {
	n := len(b)
	z := load64(b, 24)
	a := load64(b, 0) + (uint64(n)+load64(b, n-16))*k0
	bb := bits.RotateLeft64(a+z, -52)
	c := bits.RotateLeft64(a, -37)
	a += load64(b, 8)
	c += bits.RotateLeft64(a, -7)
	a += load64(b, 16)
	vf := a + z
	vs := bb + bits.RotateLeft64(a, -31) + c
	a = load64(b, 16) + load64(b, n-32)
	z = load64(b, n-8)
	bb = bits.RotateLeft64(a+z, -52)
	c = bits.RotateLeft64(a, -37)
	a += load64(b, n-24)
	c += bits.RotateLeft64(a, -7)
	a += load64(b, n-16)
	wf := a + z
	ws := bb + bits.RotateLeft64(a, -31) + c
	r := shiftMix((vf+ws)*k2 + (wf+vs)*k0)
	return shiftMix(r*k0+vs) * k2
}

func murmurHash64WithSeed(b []byte, seed uint64) uint64 {
	aligned := len(b) &^ 7
	hash := seed ^ uint64(len(b))*k3
	for i := 0; i < aligned; i += 8 {
		hash ^= shiftMix(load64(b, i)*k3) * k3
		hash *= k3
	}
	if aligned < len(b) {
		var tail [8]byte
		copy(tail[:], b[aligned:])
		hash ^= load64(tail[:], 0)
		hash *= k3
	}
	hash = shiftMix(hash) * k3
	return shiftMix(hash)
}
