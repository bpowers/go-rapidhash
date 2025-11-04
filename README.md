# go-rapidhash

A faithful, idiomatic Go port of [rapidhash](https://github.com/Nicoshev/rapidhash) V3 - a very fast, high-quality, platform-independent hashing algorithm.

Based on 'wyhash' by Wang Yi, ported by Bobby Powers from Nicolas De Carli's C implementation.

## Features

- **Fast**: ~6 GB/s throughput for large inputs on modern hardware
- **Zero allocations**: No heap allocations in the hot path
- **High quality**: Excellent avalanche characteristics and distribution
- **Three variants**: Choose the right trade-off for your use case
  - `Hash`: General-purpose, optimized for all input sizes
  - `HashMicro`: Optimized for HPC/server applications (faster for ≤512 bytes, 15-20% slower above 1KB)
  - `HashNano`: Minimal code size for mobile/embedded (fastest for ≤48 bytes)
- **Simple API**: Just bytes in, uint64 out
- **Portable**: Pure Go, works on all platforms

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

Benchmarked on Apple M4 Max:

```
BenchmarkHash/16B      ~4.2 GB/s    0 allocs/op
BenchmarkHash/64B      ~5.8 GB/s    0 allocs/op
BenchmarkHash/256B     ~5.8 GB/s    0 allocs/op
BenchmarkHash/1KB      ~5.9 GB/s    0 allocs/op
BenchmarkHash/4KB      ~6.0 GB/s    0 allocs/op
BenchmarkHash/16KB     ~6.1 GB/s    0 allocs/op
```

All three variants show similar performance characteristics, with Nano being slightly faster for very small inputs (<48 bytes) and slightly slower for larger inputs (>1KB).

## Which Variant Should I Use?

- **Hash**: Default choice for most applications. Excellent all-around performance.
- **HashMicro**: Choose if you primarily hash small to medium-sized inputs (≤512 bytes) and want maximum speed for those sizes.
- **HashNano**: Choose if code size is critical (embedded systems, mobile) and inputs are typically small (≤48 bytes).

For inputs ≤16 bytes, all variants produce identical hash values.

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
