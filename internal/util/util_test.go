package util

import "testing"

func TestAlignToPowerOf2(t *testing.T) {
	tests := []struct {
		n, want int64
	}{
		{0, 0},
		{1, 1},
		{3, 4},
		{1<<53 - 1, 1 << 53},
		{1 << 53, 1 << 53},
		{1<<53 + 1, 1 << 54},
		{1 << 62, 1 << 62},
	}

	for _, test := range tests {
		if got := AlignToPowerOf2(test.n); got != test.want {
			t.Errorf("AlignToPowerOf2(%d) = %d, want %d", test.n, got, test.want)
		}
	}
}
