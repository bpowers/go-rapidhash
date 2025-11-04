// Package rapidhash implements rapidhash V3, a very fast, high-quality,
// platform-independent hashing algorithm.
//
// This is a faithful port of the C implementation by Nicolas De Carli,
// based on 'wyhash' by Wang Yi.
//
// # Copyright (C) 2025 Bobby Powers
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.
//
// Original C implementation: https://github.com/Nicoshev/rapidhash
package rapidhash

import (
	"encoding/binary"
	"math/bits"
)

// defaultSecret contains the default secret parameters used by the hash functions.
var defaultSecret = [8]uint64{
	0x2d358dccaa6c78a5,
	0x8bb84b93962eacc9,
	0x4b33a62ed433d4a3,
	0x4d5a2da51de1aa47,
	0xa0761d6478bd642f,
	0xe7037ed1a0b428db,
	0x90ed1765281c388c,
	0xaaaaaaaaaaaaaaaa,
}

// rapidMum performs a 64×64→128-bit multiply, overwriting the input values.
// In FAST mode: sets *a to low 64 bits, *b to high 64 bits of the product.
//
//go:inline
func rapidMum(a, b *uint64) {
	hi, lo := bits.Mul64(*a, *b)
	*a = lo
	*b = hi
}

// rapidMix performs a multiply and XOR mix operation.
// Returns the XOR of the high and low 64 bits of (a * b).
//
//go:inline
func rapidMix(a, b uint64) uint64 {
	rapidMum(&a, &b)
	return a ^ b
}

// rapidRead64 reads a uint64 from the byte slice.
// Assumes little-endian (x86-64, ARM64, RISC-V).
//
//go:inline
func rapidRead64(p []byte) uint64 {
	return binary.LittleEndian.Uint64(p)
}

// rapidRead32 reads a uint32 from the byte slice and returns it as uint64.
// Assumes little-endian (x86-64, ARM64, RISC-V).
//
//go:inline
func rapidRead32(p []byte) uint64 {
	return uint64(binary.LittleEndian.Uint32(p))
}

// Hash computes a 64-bit hash of the input data using the given seed.
// This is the general-purpose rapidhash function optimized for all input sizes.
//
// The hash is deterministic: the same input and seed will always produce
// the same output. Different seeds will produce different hash values.
func Hash(key []byte, seed uint64) uint64 {
	return hashInternal(key, seed, &defaultSecret)
}

// HashMicro computes a 64-bit hash optimized for HPC and server applications.
// It is designed to minimize cache misses and compiles to approximately 140
// instructions without stack usage. It is faster for sizes up to 512 bytes,
// and only 15-20% slower for inputs above 1KB.
func HashMicro(key []byte, seed uint64) uint64 {
	return hashMicroInternal(key, seed, &defaultSecret)
}

// HashNano computes a 64-bit hash optimized for mobile and embedded applications
// where code size is a priority. It compiles to less than 100 instructions
// without stack usage. It is fastest for sizes up to 48 bytes, but may be
// considerably slower for larger inputs.
func HashNano(key []byte, seed uint64) uint64 {
	return hashNanoInternal(key, seed, &defaultSecret)
}

// hashInternal is the core implementation of the general-purpose hash function.
//
//go:inline
func hashInternal(key []byte, seed uint64, secret *[8]uint64) uint64 {
	length := uint64(len(key))
	seed ^= rapidMix(seed^secret[2], secret[1])

	var a, b uint64
	i := length

	if length <= 16 {
		if length >= 4 {
			seed ^= length
			if length >= 8 {
				a = rapidRead64(key)
				b = rapidRead64(key[length-8:])
			} else {
				a = rapidRead32(key)
				b = rapidRead32(key[length-4:])
			}
		} else if length > 0 {
			a = (uint64(key[0]) << 45) | uint64(key[length-1])
			b = uint64(key[length>>1])
		} else {
			a = 0
			b = 0
		}
	} else {
		offset := uint64(0)

		if length > 112 {
			see1 := seed
			see2 := seed
			see3 := seed
			see4 := seed
			see5 := seed
			see6 := seed

			// RAPIDHASH_UNROLLED mode: process 224 bytes at a time for maximum throughput
			for i > 224 {
				p := key[offset : offset+224 : offset+224]
				seed = rapidMix(rapidRead64(p)^secret[0], rapidRead64(p[8:])^seed)
				see1 = rapidMix(rapidRead64(p[16:])^secret[1], rapidRead64(p[24:])^see1)
				see2 = rapidMix(rapidRead64(p[32:])^secret[2], rapidRead64(p[40:])^see2)
				see3 = rapidMix(rapidRead64(p[48:])^secret[3], rapidRead64(p[56:])^see3)
				see4 = rapidMix(rapidRead64(p[64:])^secret[4], rapidRead64(p[72:])^see4)
				see5 = rapidMix(rapidRead64(p[80:])^secret[5], rapidRead64(p[88:])^see5)
				see6 = rapidMix(rapidRead64(p[96:])^secret[6], rapidRead64(p[104:])^see6)
				seed = rapidMix(rapidRead64(p[112:])^secret[0], rapidRead64(p[120:])^seed)
				see1 = rapidMix(rapidRead64(p[128:])^secret[1], rapidRead64(p[136:])^see1)
				see2 = rapidMix(rapidRead64(p[144:])^secret[2], rapidRead64(p[152:])^see2)
				see3 = rapidMix(rapidRead64(p[160:])^secret[3], rapidRead64(p[168:])^see3)
				see4 = rapidMix(rapidRead64(p[176:])^secret[4], rapidRead64(p[184:])^see4)
				see5 = rapidMix(rapidRead64(p[192:])^secret[5], rapidRead64(p[200:])^see5)
				see6 = rapidMix(rapidRead64(p[208:])^secret[6], rapidRead64(p[216:])^see6)
				offset += 224
				i -= 224
			}

			if i > 112 {
				p := key[offset : offset+112 : offset+112]
				seed = rapidMix(rapidRead64(p)^secret[0], rapidRead64(p[8:])^seed)
				see1 = rapidMix(rapidRead64(p[16:])^secret[1], rapidRead64(p[24:])^see1)
				see2 = rapidMix(rapidRead64(p[32:])^secret[2], rapidRead64(p[40:])^see2)
				see3 = rapidMix(rapidRead64(p[48:])^secret[3], rapidRead64(p[56:])^see3)
				see4 = rapidMix(rapidRead64(p[64:])^secret[4], rapidRead64(p[72:])^see4)
				see5 = rapidMix(rapidRead64(p[80:])^secret[5], rapidRead64(p[88:])^see5)
				see6 = rapidMix(rapidRead64(p[96:])^secret[6], rapidRead64(p[104:])^see6)
				offset += 112
				i -= 112
			}

			seed ^= see1
			see2 ^= see3
			see4 ^= see5
			seed ^= see6
			see2 ^= see4
			seed ^= see2
		}

		if i > 16 {
			seed = rapidMix(rapidRead64(key[offset:])^secret[2], rapidRead64(key[offset+8:])^seed)
			if i > 32 {
				seed = rapidMix(rapidRead64(key[offset+16:])^secret[2], rapidRead64(key[offset+24:])^seed)
				if i > 48 {
					seed = rapidMix(rapidRead64(key[offset+32:])^secret[1], rapidRead64(key[offset+40:])^seed)
					if i > 64 {
						seed = rapidMix(rapidRead64(key[offset+48:])^secret[1], rapidRead64(key[offset+56:])^seed)
						if i > 80 {
							seed = rapidMix(rapidRead64(key[offset+64:])^secret[2], rapidRead64(key[offset+72:])^seed)
							if i > 96 {
								seed = rapidMix(rapidRead64(key[offset+80:])^secret[1], rapidRead64(key[offset+88:])^seed)
							}
						}
					}
				}
			}
		}

		// Read last 16 and 8 bytes from end of original buffer
		a = rapidRead64(key[length-16:]) ^ i
		b = rapidRead64(key[length-8:])
	}

	a ^= secret[1]
	b ^= seed
	rapidMum(&a, &b)
	return rapidMix(a^secret[7], b^secret[1]^i)
}

// hashMicroInternal is the core implementation of the micro hash function.
//
//go:inline
func hashMicroInternal(key []byte, seed uint64, secret *[8]uint64) uint64 {
	length := uint64(len(key))
	seed ^= rapidMix(seed^secret[2], secret[1])

	var a, b uint64
	i := length

	if length <= 16 {
		if length >= 4 {
			seed ^= length
			if length >= 8 {
				a = rapidRead64(key)
				b = rapidRead64(key[length-8:])
			} else {
				a = rapidRead32(key)
				b = rapidRead32(key[length-4:])
			}
		} else if length > 0 {
			a = (uint64(key[0]) << 45) | uint64(key[length-1])
			b = uint64(key[length>>1])
		} else {
			a = 0
			b = 0
		}
	} else {
		offset := uint64(0)

		if i > 80 {
			see1 := seed
			see2 := seed
			see3 := seed
			see4 := seed

			for i > 80 {
				p := key[offset : offset+80 : offset+80]
				seed = rapidMix(rapidRead64(p)^secret[0], rapidRead64(p[8:])^seed)
				see1 = rapidMix(rapidRead64(p[16:])^secret[1], rapidRead64(p[24:])^see1)
				see2 = rapidMix(rapidRead64(p[32:])^secret[2], rapidRead64(p[40:])^see2)
				see3 = rapidMix(rapidRead64(p[48:])^secret[3], rapidRead64(p[56:])^see3)
				see4 = rapidMix(rapidRead64(p[64:])^secret[4], rapidRead64(p[72:])^see4)
				offset += 80
				i -= 80
			}

			seed ^= see1
			see2 ^= see3
			seed ^= see4
			seed ^= see2
		}

		if i > 16 {
			seed = rapidMix(rapidRead64(key[offset:])^secret[2], rapidRead64(key[offset+8:])^seed)
			if i > 32 {
				seed = rapidMix(rapidRead64(key[offset+16:])^secret[2], rapidRead64(key[offset+24:])^seed)
				if i > 48 {
					seed = rapidMix(rapidRead64(key[offset+32:])^secret[1], rapidRead64(key[offset+40:])^seed)
					if i > 64 {
						seed = rapidMix(rapidRead64(key[offset+48:])^secret[1], rapidRead64(key[offset+56:])^seed)
					}
				}
			}
		}

		a = rapidRead64(key[length-16:]) ^ i
		b = rapidRead64(key[length-8:])
	}

	a ^= secret[1]
	b ^= seed
	rapidMum(&a, &b)
	return rapidMix(a^secret[7], b^secret[1]^i)
}

// hashNanoInternal is the core implementation of the nano hash function.
//
//go:inline
func hashNanoInternal(key []byte, seed uint64, secret *[8]uint64) uint64 {
	length := uint64(len(key))
	seed ^= rapidMix(seed^secret[2], secret[1])

	var a, b uint64
	i := length

	if length <= 16 {
		if length >= 4 {
			seed ^= length
			if length >= 8 {
				a = rapidRead64(key)
				b = rapidRead64(key[length-8:])
			} else {
				a = rapidRead32(key)
				b = rapidRead32(key[length-4:])
			}
		} else if length > 0 {
			a = (uint64(key[0]) << 45) | uint64(key[length-1])
			b = uint64(key[length>>1])
		} else {
			a = 0
			b = 0
		}
	} else {
		offset := uint64(0)

		if i > 48 {
			see1 := seed
			see2 := seed

			for i > 48 {
				p := key[offset : offset+48 : offset+48]
				seed = rapidMix(rapidRead64(p)^secret[0], rapidRead64(p[8:])^seed)
				see1 = rapidMix(rapidRead64(p[16:])^secret[1], rapidRead64(p[24:])^see1)
				see2 = rapidMix(rapidRead64(p[32:])^secret[2], rapidRead64(p[40:])^see2)
				offset += 48
				i -= 48
			}

			seed ^= see1
			seed ^= see2
		}

		if i > 16 {
			seed = rapidMix(rapidRead64(key[offset:])^secret[2], rapidRead64(key[offset+8:])^seed)
			if i > 32 {
				seed = rapidMix(rapidRead64(key[offset+16:])^secret[2], rapidRead64(key[offset+24:])^seed)
			}
		}

		a = rapidRead64(key[length-16:]) ^ i
		b = rapidRead64(key[length-8:])
	}

	a ^= secret[1]
	b ^= seed
	rapidMum(&a, &b)
	return rapidMix(a^secret[7], b^secret[1]^i)
}
