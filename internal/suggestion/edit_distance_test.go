package suggestion

import "testing"

func TestEditDistance(test *testing.T) {
	cases := []struct {
		first    string
		second   string
		expected int
	}{
		{"", "", 0},
		{"--wat", "--wat", 0},
		{"--wat", "--wasm", 2},
		{"--outptu", "--output", 2},
		{"", "abc", 3},
		{"abc", "", 3},
		{"get_local", "local.get", 8},
		{"i32.ad", "i32.add", 1},
		{"i32.sub", "i64.sub", 2},
	}
	for _, item := range cases {
		if actual := EditDistance(item.first, item.second); actual != item.expected {
			test.Errorf("EditDistance(%q, %q) = %d, expected %d", item.first, item.second, actual, item.expected)
		}
		if reversed := EditDistance(item.second, item.first); reversed != item.expected {
			test.Errorf("EditDistance(%q, %q) = %d, expected %d", item.second, item.first, reversed, item.expected)
		}
	}
}
