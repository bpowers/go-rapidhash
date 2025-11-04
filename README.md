# go-rapidhash

A faithful, idiomatic Go port of [rapidhash](https://github.com/Nicoshev/rapidhash) V3 - a very fast, high-quality, platform-independent hashing algorithm.

Based on 'wyhash' by Wang Yi, ported by Bobby Powers from Nicolas De Carli's C implementation.

## Features

- **Fast**: 50+ GB/s throughput for large inputs (73% of C implementation speed)
- **Zero allocations**: No heap allocations in the hot path
- **High quality**: Excellent avalanche characteristics and distribution
- **Three variants**: Choose the right trade-off for your use case
  - `Hash`: General-purpose, optimized for all input sizes
  - `HashMicro`: Optimized for HPC/server applications
  - `HashNano`: Minimal code size for mobile/embedded
- **Simple API**: Just bytes in, uint64 out
- **Pure Go**: No unsafe, no assembly - just fast, idiomatic Go

## Installation

```bash
go get github.com/bpowers/go-rapidhash
```

## Usage

```go
package main

import (
    "fmt"
    "github.com/bpowers/go-rapidhash"
)

func main() {
    data := []byte("Hello, World!")

    // Basic hashing with seed 0
    hash := rapidhash.Hash(data, 0)
    fmt.Printf("Hash: 0x%x\n", hash)

    // With a custom seed
    seededHash := rapidhash.Hash(data, 12345)
    fmt.Printf("Seeded: 0x%x\n", seededHash)

    // Using the micro variant (optimized for small/medium inputs)
    microHash := rapidhash.HashMicro(data, 0)
    fmt.Printf("Micro: 0x%x\n", microHash)

    // Using the nano variant (minimal code size)
    nanoHash := rapidhash.HashNano(data, 0)
    fmt.Printf("Nano: 0x%x\n", nanoHash)
}
```

## Performance

Benchmarked on Apple M4 Max (go1.21):

```
Size    Hash          Micro         Nano          Allocs
16B     8.0 GB/s      8.0 GB/s      8.1 GB/s      0
64B     14.5 GB/s     14.6 GB/s     18.3 GB/s     0
256B    33.9 GB/s     35.4 GB/s     34.2 GB/s     0
1KB     48.3 GB/s     43.2 GB/s     39.3 GB/s     0
4KB     51.7 GB/s     49.2 GB/s     37.5 GB/s     0
```

**Key Optimizations:**
- Eliminated interface dispatch in hot loops (hardcoded little-endian)
- Zero bounds checks via 3-index slice expressions
- Loop unrolling for maximum throughput (RAPIDHASH_UNROLLED mode)

Achieves **52 GB/s** on 4KB inputs - **73% of C implementation** performance (71 GB/s) using only safe, idiomatic Go.

## Which Variant Should I Use?

- **Hash**: Default choice. Best for large inputs (>1KB). Achieves 52 GB/s on 4KB.
- **HashMicro**: Optimized for medium inputs (256B-1KB). Achieves 35 GB/s on 256B.
- **HashNano**: Best for small inputs (<64B). Achieves 18 GB/s on 64B, trades throughput for code size.

**All variants are fast** - choose based on your typical input size. For inputs ≤16 bytes, all variants produce identical hash values and similar performance.

## Testing

The implementation is validated against the original C implementation using extensive test vectors:

```bash
go test -v
```

Run benchmarks:

```bash
go test -bench=. -benchmem
```

## License

MIT License - see LICENSE file for details.

Original C implementation by Nicolas De Carli.
Based on 'wyhash' by Wang Yi.
Go port by Bobby Powers.
