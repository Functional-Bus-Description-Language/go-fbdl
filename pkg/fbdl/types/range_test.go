package types

import "testing"

func TestSingleRangeWidth(t *testing.T) {
	var tests = []struct {
		sr   SingleRange
		want int64
	}{
		{SingleRange{Start: 0, End: 1}, 1},
		{SingleRange{Start: 0, End: 14}, 4},
		{SingleRange{Start: 0, End: 15}, 4},
		{SingleRange{Start: 0, End: 16}, 5},
		{SingleRange{Start: 130, End: 255}, 8},
		{SingleRange{Start: 245, End: 256}, 9},
	}

	for i, test := range tests {
		if test.sr.BitWidth() != test.want {
			t.Fatalf("%d: got %d, want %d", i, test.sr.BitWidth(), test.want)
		}
	}
}

func TestArrayRangeWidth(t *testing.T) {
	var tests = []struct {
		mr   ArrayRange
		want int64
	}{
		{
			ArrayRange{
				SingleRange{Start: 0, End: 1}, SingleRange{Start: 0, End: 15},
			},
			4,
		},
		{
			ArrayRange{
				SingleRange{Start: 0, End: 1023}, SingleRange{Start: 400, End: 510},
			},
			10,
		},
		{
			ArrayRange{
				SingleRange{Start: 0, End: 7}, SingleRange{Start: 10, End: 36}, SingleRange{Start: 40, End: 250},
			},
			8,
		},
	}

	for i, test := range tests {
		if test.mr.BitWidth() != test.want {
			t.Fatalf("%d: got %d, want %d", i, test.mr.BitWidth(), test.want)
		}
	}
}

func TestRangeOverlaps(t *testing.T) {
	tests := []struct {
		name        string
		left, right Range
		want        bool
	}{
		{
			"shared endpoint",
			SingleRange{Start: 1, End: 3},
			SingleRange{Start: 3, End: 4},
			true,
		},
		{
			"contained singleton",
			SingleRange{Start: 1, End: 3},
			SingleRange{Start: 2, End: 2},
			true,
		},
		{
			"adjacent ranges",
			SingleRange{Start: 1, End: 3},
			SingleRange{Start: 4, End: 7},
			false,
		},
		{
			"array member",
			SingleRange{Start: 1, End: 3},
			ArrayRange{{Start: 8, End: 10}, {Start: 1, End: 3}},
			true,
		},
		{
			"array gap",
			SingleRange{Start: 4, End: 7},
			ArrayRange{{Start: 8, End: 10}, {Start: 1, End: 3}},
			false,
		},
		{
			"overlapping arrays",
			ArrayRange{{Start: 8, End: 10}, {Start: 1, End: 3}},
			ArrayRange{{Start: 5, End: 6}, {Start: 3, End: 4}},
			true,
		},
		{
			"disjoint arrays",
			ArrayRange{{Start: 8, End: 10}, {Start: 1, End: 3}},
			ArrayRange{{Start: 4, End: 7}, {Start: 11, End: 12}},
			false,
		},
		{
			"empty array",
			ArrayRange{{Start: 8, End: 10}, {Start: 1, End: 3}},
			ArrayRange{},
			false,
		},
		{
			"pointers",
			&SingleRange{Start: 1, End: 3},
			&ArrayRange{{Start: 8, End: 10}, {Start: 1, End: 3}},
			true,
		},
	}

	for _, test := range tests {
		if got := test.left.Overlaps(test.right); got != test.want {
			t.Errorf("%s: left.Overlaps(right) = %t, want %t", test.name, got, test.want)
		}
		if got := test.right.Overlaps(test.left); got != test.want {
			t.Errorf("%s: right.Overlaps(left) = %t, want %t", test.name, got, test.want)
		}
	}
}
