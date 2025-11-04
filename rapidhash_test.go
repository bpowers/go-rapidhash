package rapidhash

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testVector represents a test case with input, seed, and expected hash values
type testVector struct {
	input         []byte
	seed          uint64
	expectedHash  uint64
	expectedMicro uint64
	expectedNano  uint64
}

// Generated test vectors from the C implementation
var testVectors = []testVector{
	// empty (len=0, seed=0x0)
	{[]byte{}, 0x0, 0x338dc4be2cecdae, 0x338dc4be2cecdae, 0x338dc4be2cecdae},
	// 1 byte (len=1, seed=0x0)
	{[]byte{0x42}, 0x0, 0xdf39ad7f42b5c997, 0xdf39ad7f42b5c997, 0xdf39ad7f42b5c997},
	// 3 bytes (len=3, seed=0x0)
	{[]byte{0x01, 0x02, 0x03}, 0x0, 0x1adbce663d9a75a6, 0x1adbce663d9a75a6, 0x1adbce663d9a75a6},
	// 4 bytes (len=4, seed=0x0)
	{[]byte{0xde, 0xad, 0xbe, 0xef}, 0x0, 0x3faf8cd66e874f03, 0x3faf8cd66e874f03, 0x3faf8cd66e874f03},
	// 7 bytes (len=7, seed=0x0)
	{[]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07}, 0x0, 0x882c9ab41aa6037a, 0x882c9ab41aa6037a, 0x882c9ab41aa6037a},
	// 8 bytes (len=8, seed=0x0)
	{[]byte{0x00, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77}, 0x0, 0xe4c6bfcfaf1f80d1, 0xe4c6bfcfaf1f80d1, 0xe4c6bfcfaf1f80d1},
	// 15 bytes (len=15, seed=0x0)
	{[]byte{0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e}, 0x0, 0x8ec6dfea933104bb, 0x8ec6dfea933104bb, 0x8ec6dfea933104bb},
	// 16 bytes (len=16, seed=0x0)
	{[]byte{0x00, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88, 0x99, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}, 0x0, 0x1a32399179c20bd9, 0x1a32399179c20bd9, 0x1a32399179c20bd9},
	// 17 bytes (len=17, seed=0x0)
	{[]byte{0x64, 0x65, 0x66, 0x67, 0x68, 0x69, 0x6a, 0x6b, 0x6c, 0x6d, 0x6e, 0x6f, 0x70, 0x71, 0x72, 0x73, 0x74}, 0x0, 0xe2416cd4ea7bf627, 0xe2416cd4ea7bf627, 0xe2416cd4ea7bf627},
	// 31 bytes (len=31, seed=0x0)
	{makeSeq(31, func(i int) byte { return byte(i * 3) }), 0x0, 0x735e537e1601d990, 0x735e537e1601d990, 0x735e537e1601d990},
	// 32 bytes (len=32, seed=0x0)
	{makeSeq(32, func(i int) byte { return byte(255 - i) }), 0x0, 0xcc8d52ced5fe0ca2, 0xcc8d52ced5fe0ca2, 0xcc8d52ced5fe0ca2},
	// 48 bytes (len=48, seed=0x0)
	{makeSeq(48, func(i int) byte { return byte(i ^ 0xAA) }), 0x0, 0x8a47ab410f705114, 0x8a47ab410f705114, 0x8a47ab410f705114},
	// 49 bytes (len=49, seed=0x0) - crosses nano threshold
	{makeSeq(49, func(i int) byte { return byte(i * 5) }), 0x0, 0x43d1b9d98d345fc0, 0x43d1b9d98d345fc0, 0xb74637d15cb68922},
	// 64 bytes (len=64, seed=0x0)
	{makeSeq(64, func(i int) byte { return byte(i * 7) }), 0x0, 0x70441ff0f0d14f25, 0x70441ff0f0d14f25, 0x8ec1754c035f231a},
	// 80 bytes (len=80, seed=0x0)
	{makeSeq(80, func(i int) byte { return byte(i + 50) }), 0x0, 0x14f647972db06495, 0x14f647972db06495, 0x86138f3aed3bc32f},
	// 81 bytes (len=81, seed=0x0) - crosses micro threshold
	{makeSeq(81, func(i int) byte { return byte(i * 11) }), 0x0, 0x50570f598f788242, 0xef6336dd1ba45a64, 0xc19b514aaa3b7c15},
	// 111 bytes (len=111, seed=0x0)
	{makeSeq(111, func(i int) byte { return byte(i ^ 0x55) }), 0x0, 0x1624bbcd8cf1e95d, 0x6ac4c6784931d5fe, 0xf7ff774dd93c8550},
	// 112 bytes (len=112, seed=0x0)
	{makeSeq(112, func(i int) byte { return byte(i * 13) }), 0x0, 0xec25987d6aa743a2, 0xaf9cf9323eaba719, 0x33fc5a60982bdbf1},
	// 113 bytes (len=113, seed=0x0) - crosses main hash threshold
	{makeSeq(113, func(i int) byte { return byte(i + 200) }), 0x0, 0x540e942be9ab52fa, 0x73f7d752435d6af4, 0xd74d6595dbf3e11c},
	// 256 bytes (len=256, seed=0x0)
	{makeSeq(256, func(i int) byte { return byte(i) }), 0x0, 0xa2f383f4b9260b9d, 0x2e92313653ff5963, 0xcebe53de18834b6},

	// Test with different seeds
	// empty (len=0, seed=0x1)
	{[]byte{}, 0x1, 0xad700ecdf353d5ca, 0xad700ecdf353d5ca, 0xad700ecdf353d5ca},
	// 16 bytes (len=16, seed=0x1)
	{[]byte{0x00, 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77, 0x88, 0x99, 0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}, 0x1, 0x121450992b0e5fda, 0x121450992b0e5fda, 0x121450992b0e5fda},
	// 256 bytes (len=256, seed=0x1)
	{makeSeq(256, func(i int) byte { return byte(i) }), 0x1, 0x982e159af4441d88, 0x8de72fbf1347f47, 0xa41a75f2bda3a14e},

	// seed=0xdeadbeef
	{[]byte{}, 0xdeadbeef, 0x842e1a82b8ea7243, 0x842e1a82b8ea7243, 0x842e1a82b8ea7243},
	{[]byte{0x42}, 0xdeadbeef, 0x9d52e76fc2ad3224, 0x9d52e76fc2ad3224, 0x9d52e76fc2ad3224},
	{makeSeq(256, func(i int) byte { return byte(i) }), 0xdeadbeef, 0x4f027732b1d41a8, 0xb0cc96745c8c0da4, 0x41d36e44843dae87},

	// seed=0xffffffffffffffff
	{[]byte{}, 0xffffffffffffffff, 0x9a9c59147a213be8, 0x9a9c59147a213be8, 0x9a9c59147a213be8},
	{[]byte{0x42}, 0xffffffffffffffff, 0xc8be276a3d04f3b, 0xc8be276a3d04f3b, 0xc8be276a3d04f3b},
	{makeSeq(256, func(i int) byte { return byte(i) }), 0xffffffffffffffff, 0xb8f0d140db6af556, 0x7ab2bd83fac4c85c, 0x19f20d981a43762d},
}

// makeSeq creates a byte slice by applying a function to each index
func makeSeq(n int, f func(int) byte) []byte {
	result := make([]byte, n)
	for i := 0; i < n; i++ {
		result[i] = f(i)
	}
	return result
}

func TestHash(t *testing.T) {
	for _, tv := range testVectors {
		t.Run("", func(t *testing.T) {
			got := Hash(tv.input, tv.seed)
			assert.Equal(t, tv.expectedHash, got)
		})
	}
}

func TestHashMicro(t *testing.T) {
	for _, tv := range testVectors {
		t.Run("", func(t *testing.T) {
			got := HashMicro(tv.input, tv.seed)
			assert.Equal(t, tv.expectedMicro, got)
		})
	}
}

func TestHashNano(t *testing.T) {
	for _, tv := range testVectors {
		t.Run("", func(t *testing.T) {
			got := HashNano(tv.input, tv.seed)
			assert.Equal(t, tv.expectedNano, got)
		})
	}
}

func TestHashConsistency(t *testing.T) {
	testData := []byte("The quick brown fox jumps over the lazy dog")

	// Same input and seed should always produce the same output
	hash1 := Hash(testData, 0)
	hash2 := Hash(testData, 0)
	assert.Equal(t, hash1, hash2)

	// Different seeds should produce different outputs
	hash3 := Hash(testData, 1)
	assert.NotEqual(t, hash1, hash3)
}

func TestHashEdgeCases(t *testing.T) {
	t.Run("nil input", func(t *testing.T) {
		require.NotPanics(t, func() {
			Hash(nil, 0)
		})
	})

	t.Run("empty slice", func(t *testing.T) {
		hash := Hash([]byte{}, 0)
		assert.Equal(t, uint64(0x338dc4be2cecdae), hash)
	})

	t.Run("single byte boundary", func(t *testing.T) {
		for i := 0; i < 256; i++ {
			Hash([]byte{byte(i)}, 0)
		}
	})
}

func TestHashSeedVariation(t *testing.T) {
	data := []byte("test data")
	hashes := make(map[uint64]bool)

	// Test various seeds produce different hashes
	seeds := []uint64{0, 1, 42, 0xDEADBEEF, 0xFFFFFFFFFFFFFFFF}
	for _, seed := range seeds {
		hash := Hash(data, seed)
		assert.False(t, hashes[hash], "duplicate hash for different seed")
		hashes[hash] = true
	}
}

func TestHashAvalanche(t *testing.T) {
	// Single bit change in input should cause significant change in output
	input1 := []byte{0x00, 0x00, 0x00, 0x00}
	input2 := []byte{0x01, 0x00, 0x00, 0x00}

	hash1 := Hash(input1, 0)
	hash2 := Hash(input2, 0)

	// Count bit differences
	xor := hash1 ^ hash2
	bitDiff := 0
	for xor != 0 {
		bitDiff++
		xor &= xor - 1
	}

	// Expect significant avalanche (ideally around 32 bits different for a 64-bit hash)
	assert.Greater(t, bitDiff, 20, "insufficient avalanche effect")
}

func TestVariantComparison(t *testing.T) {
	// For small inputs (<=16 bytes), all variants should produce the same hash
	smallInputs := [][]byte{
		{},
		{0x42},
		{0x01, 0x02, 0x03, 0x04},
		{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08},
		makeSeq(16, func(i int) byte { return byte(i) }),
	}

	for _, input := range smallInputs {
		hash := Hash(input, 0)
		micro := HashMicro(input, 0)
		nano := HashNano(input, 0)

		assert.Equal(t, hash, micro, "Hash and HashMicro should match for len=%d", len(input))
		assert.Equal(t, hash, nano, "Hash and HashNano should match for len=%d", len(input))
	}

	// For larger inputs, variants may differ
	// This is expected as they use different loop unrolling strategies
	largeInput := makeSeq(256, func(i int) byte { return byte(i) })
	hash := Hash(largeInput, 0)
	micro := HashMicro(largeInput, 0)
	nano := HashNano(largeInput, 0)

	// All should produce valid hashes (non-zero in this case)
	assert.NotZero(t, hash)
	assert.NotZero(t, micro)
	assert.NotZero(t, nano)
}
