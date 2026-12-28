package wat

import (
	"math"
	"testing"
)

func TestClassifyNumber(test *testing.T) {
	cases := []struct {
		text     string
		expected numberClass
	}{
		{"0", numberInteger}, {"-12", numberInteger}, {"+0x1F", numberInteger}, {"1_000", numberInteger}, {"0xAB_cd", numberInteger},
		{"1.", numberFloat}, {"1.5", numberFloat}, {"1e5", numberFloat}, {"1.e-5", numberFloat}, {"1.5E+10", numberFloat}, {"0x1.", numberFloat},
		{"0x1.8", numberFloat}, {"0x1p3", numberFloat}, {"0x1.8P-3", numberFloat}, {"inf", numberFloat}, {"-inf", numberFloat}, {"nan", numberFloat},
		{"+nan", numberFloat}, {"nan:0x1", numberFloat}, {"-nan:0x7f_ff", numberFloat}, {"1_0.0_1e1_0", numberFloat},
		{"", numberInvalid}, {"+", numberInvalid}, {"0x", numberInvalid}, {"1_", numberInvalid}, {"_1", numberInvalid}, {"1__0", numberInvalid},
		{".5", numberInvalid}, {"1e", numberInvalid}, {"1e+", numberInvalid}, {"0x1p", numberInvalid}, {"0x1e5p0x1", numberInvalid}, {"1p3", numberInvalid},
		{"nan:1", numberInvalid}, {"nan:0x", numberInvalid}, {"nan:0xg", numberInvalid}, {"infinity", numberInvalid}, {"Inf", numberInvalid},
		{"0X1", numberInvalid}, {"1.5.5", numberInvalid}, {"--1", numberInvalid}, {"i32", numberInvalid}, {"1._5", numberInvalid}, {"0x1.8e3", numberFloat},
	}
	for _, current := range cases {
		if classifyNumber([]byte(current.text)) != current.expected {
			test.Errorf("classifyNumber(%q) = %d, expected %d", current.text, classifyNumber([]byte(current.text)), current.expected)
		}
	}
}

func TestParseSignedOrUnsigned(test *testing.T) {
	cases := []struct {
		text     string
		bitWidth uint
		expected uint64
		inRange  bool
	}{
		{"255", 8, 255, true}, {"256", 8, 0, false}, {"-128", 8, 0x80, true}, {"-129", 8, 0, false}, {"-1", 8, 0xFF, true},
		{"65535", 16, 65535, true}, {"-32768", 16, 0x8000, true}, {"65536", 16, 0, false},
		{"4294967295", 32, 0xFFFFFFFF, true}, {"4294967296", 32, 0, false}, {"-2147483648", 32, 0x80000000, true}, {"-2147483649", 32, 0, false},
		{"18446744073709551615", 64, math.MaxUint64, true}, {"18446744073709551616", 64, 0, false},
		{"-9223372036854775808", 64, 1 << 63, true}, {"-9223372036854775809", 64, 0, false},
		{"0x1_0000_0000_0000_0000", 64, 0, false}, {"-0", 32, 0, true}, {"999999999999999999999999999999", 64, 0, false},
	}
	for _, current := range cases {
		value, inRange := parseSignedOrUnsigned([]byte(current.text), current.bitWidth)
		if inRange != current.inRange || (inRange && value != current.expected) {
			test.Errorf("parseSignedOrUnsigned(%q, %d) = %#x, %v", current.text, current.bitWidth, value, inRange)
		}
	}
}

func TestParseFloatBits(test *testing.T) {
	cases := []struct {
		text     string
		bitSize  int
		expected uint64
		inRange  bool
	}{
		{"1", 32, 0x3F800000, true}, {"-1.5", 32, 0xBFC00000, true}, {"0x1p0", 64, 0x3FF0000000000000, true},
		{"1_0.5", 64, math.Float64bits(10.5), true}, {"0x1_0.8", 64, math.Float64bits(16.5), true},
		{"3.4028235e38", 32, 0x7F7FFFFF, true}, {"3.40282356779733661637539395458142568447e38", 32, 0x7F7FFFFF, true},
		{"3.40282356779733661637539395458142568448e38", 32, 0, false}, {"0x1.ffffffp127", 32, 0, false}, {"0x1.fffffefp127", 32, 0x7F7FFFFF, true},
		{"1e39", 32, 0, false}, {"-1e39", 32, 0, false}, {"1.7976931348623158e308", 64, 0x7FEFFFFFFFFFFFFF, true},
		{"1.7976931348623159e308", 64, 0, false}, {"0x1p1024", 64, 0, false}, {"1e999999999", 64, 0, false},
		{"1e-999999999", 64, 0, true}, {"-1e-999999999", 32, 0x80000000, true}, {"0x0p99999", 32, 0, true},
		{"nan:0x400000", 32, 0x7FC00000, true}, {"nan:0x800000", 32, 0, false}, {"nan:0x0", 32, 0, false}, {"nan:0x0", 64, 0, false},
		{"nan:0x10000000000000", 64, 0, false}, {"nan:0x8000000000000", 64, 0x7FF8000000000000, true},
	}
	for _, current := range cases {
		if classifyNumber([]byte(current.text)) == numberInvalid {
			test.Errorf("%q is not classified as a number", current.text)
		}
		bits, inRange := parseFloatBits([]byte(current.text), current.bitSize)
		if inRange != current.inRange || (inRange && bits != current.expected) {
			test.Errorf("parseFloatBits(%q, %d) = %#x, %v; expected %#x, %v", current.text, current.bitSize, bits, inRange, current.expected, current.inRange)
		}
	}
}

// TestFloatTextRoundTrip checks that every printed float reads back to the same bits.
func TestFloatTextRoundTrip(test *testing.T) {
	seed := uint64(0x9E3779B97F4A7C15)
	nextRandom := func() uint64 {
		seed ^= seed << 13
		seed ^= seed >> 7
		seed ^= seed << 17
		return seed
	}
	samples64 := []uint64{0, 1 << 63, 1, 0x000FFFFFFFFFFFFF, 0x0010000000000000, 0x7FEFFFFFFFFFFFFF, 0x7FF0000000000000, 0xFFF0000000000000,
		0x7FF8000000000000, 0xFFF8000000000000, 0x7FF0000000000001, 0x7FFFFFFFFFFFFFFF, 0xFFF4000000000000, math.Float64bits(0.1), math.Float64bits(1e21), math.Float64bits(1e-7)}
	for count := 0; count < 20000; count++ {
		samples64 = append(samples64, nextRandom())
	}
	for _, bits := range samples64 {
		text := appendFloat64(nil, bits)
		again, inRange := parseFloatBits(text, 64)
		if classifyNumber(text) == numberInvalid || !inRange || again != bits {
			test.Fatalf("f64 %#x printed as %q and read back as %#x (%v)", bits, text, again, inRange)
		}
		narrow := uint32(bits >> 17)
		text = appendFloat32(nil, narrow)
		again, inRange = parseFloatBits(text, 32)
		if classifyNumber(text) == numberInvalid || !inRange || uint32(again) != narrow {
			test.Fatalf("f32 %#x printed as %q and read back as %#x (%v)", narrow, text, again, inRange)
		}
	}
	for _, bits := range []uint32{0, 1 << 31, 1, 0x007FFFFF, 0x00800000, 0x7F7FFFFF, 0x7F800000, 0xFF800000, 0x7FC00000, 0xFFC00000, 0x7F800001, 0xFFFFFFFF, 0x7FA00000} {
		text := appendFloat32(nil, bits)
		again, inRange := parseFloatBits(text, 32)
		if !inRange || uint32(again) != bits {
			test.Fatalf("f32 %#x printed as %q and read back as %#x (%v)", bits, text, again, inRange)
		}
	}
}
