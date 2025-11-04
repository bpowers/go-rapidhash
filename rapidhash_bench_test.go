package rapidhash

import (
	"testing"
)

// Benchmark sizes covering all the critical thresholds
var benchmarkSizes = []int{
	0,     // empty
	1,     // tiny
	4,     // small
	8,     // 8-byte aligned
	16,    // threshold for small input fast path
	32,    // medium
	48,    // nano threshold
	64,    // cache line
	80,    // micro threshold
	112,   // main hash threshold
	128,   // power of 2
	256,   // larger
	512,   // half KB
	1024,  // 1 KB
	4096,  // 4 KB
	16384, // 16 KB
}

// generateBenchmarkData creates test data of the specified size
func generateBenchmarkData(size int) []byte {
	data := make([]byte, size)
	for i := range data {
		data[i] = byte(i)
	}
	return data
}

// Benchmark Hash function across all sizes
func BenchmarkHash(b *testing.B) {
	for _, size := range benchmarkSizes {
		data := generateBenchmarkData(size)
		b.Run(formatSize(size), func(b *testing.B) {
			b.SetBytes(int64(size))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = Hash(data, 0)
			}
		})
	}
}

// Benchmark HashMicro function across all sizes
func BenchmarkHashMicro(b *testing.B) {
	for _, size := range benchmarkSizes {
		data := generateBenchmarkData(size)
		b.Run(formatSize(size), func(b *testing.B) {
			b.SetBytes(int64(size))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = HashMicro(data, 0)
			}
		})
	}
}

// Benchmark HashNano function across all sizes
func BenchmarkHashNano(b *testing.B) {
	for _, size := range benchmarkSizes {
		data := generateBenchmarkData(size)
		b.Run(formatSize(size), func(b *testing.B) {
			b.SetBytes(int64(size))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = HashNano(data, 0)
			}
		})
	}
}

// Benchmark all three variants for comparison
func BenchmarkComparison(b *testing.B) {
	sizes := []int{16, 64, 256, 1024, 4096}
	for _, size := range sizes {
		data := generateBenchmarkData(size)

		b.Run(formatSize(size)+"/Hash", func(b *testing.B) {
			b.SetBytes(int64(size))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = Hash(data, 0)
			}
		})

		b.Run(formatSize(size)+"/Micro", func(b *testing.B) {
			b.SetBytes(int64(size))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = HashMicro(data, 0)
			}
		})

		b.Run(formatSize(size)+"/Nano", func(b *testing.B) {
			b.SetBytes(int64(size))
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				_ = HashNano(data, 0)
			}
		})
	}
}

func formatSize(size int) string {
	if size == 0 {
		return "0B"
	} else if size < 1024 {
		return string(rune('0'+size/100)) + string(rune('0'+(size/10)%10)) + string(rune('0'+size%10)) + "B"
	} else if size < 1024*1024 {
		kb := size / 1024
		if kb < 10 {
			return string(rune('0'+kb)) + "KB"
		}
		return string(rune('0'+kb/10)) + string(rune('0'+kb%10)) + "KB"
	}
	mb := size / (1024 * 1024)
	return string(rune('0'+mb)) + "MB"
}
