package types

import (
	"math"
	"testing"
)

func init() {
	busWidth = 32
}

func TestMakeSingle(t *testing.T) {
	var tests = []struct {
		baseAddr int64
		baseBit  int64
		width    int64
		want     Access
	}{
		{0, 0, 1,
			Access{
				Type:          "SingleOneReg",
				RegCount:      1,
				RegWidth:      32,
				ItemCount:     1,
				ItemWidth:     1,
				StartAddr:     0,
				EndAddr:       0,
				StartBit:      0,
				EndBit:        0,
				StartRegWidth: 1,
				EndRegWidth:   1,
			},
		},
		{1, 31, 2,
			Access{
				Type:          "SingleNRegs",
				RegCount:      2,
				RegWidth:      32,
				ItemCount:     1,
				ItemWidth:     2,
				StartAddr:     1,
				EndAddr:       2,
				StartBit:      31,
				EndBit:        0,
				StartRegWidth: 1,
				EndRegWidth:   1,
			},
		},
		{2, 30, 57,
			Access{
				Type:          "SingleNRegs",
				RegCount:      3,
				RegWidth:      32,
				ItemCount:     1,
				ItemWidth:     57,
				StartAddr:     2,
				EndAddr:       4,
				StartBit:      30,
				EndBit:        22,
				StartRegWidth: 2,
				EndRegWidth:   23,
			},
		},
		{3, 0, 32,
			Access{
				Type:          "SingleOneReg",
				RegCount:      1,
				RegWidth:      32,
				ItemCount:     1,
				ItemWidth:     32,
				StartAddr:     3,
				EndAddr:       3,
				StartBit:      0,
				EndBit:        31,
				StartRegWidth: 32,
				EndRegWidth:   32,
			},
		},
		{4, 30, 34,
			Access{
				Type:          "SingleNRegs",
				RegCount:      2,
				RegWidth:      32,
				ItemCount:     1,
				ItemWidth:     34,
				StartAddr:     4,
				EndAddr:       5,
				StartBit:      30,
				EndBit:        31,
				StartRegWidth: 2,
				EndRegWidth:   32,
			},
		},
		{5, 30, 35,
			Access{
				Type:          "SingleNRegs",
				RegCount:      3,
				RegWidth:      32,
				ItemCount:     1,
				ItemWidth:     35,
				StartAddr:     5,
				EndAddr:       7,
				StartBit:      30,
				EndBit:        0,
				StartRegWidth: 2,
				EndRegWidth:   1,
			},
		},
	}

	for i, test := range tests {
		got := MakeSingleAccess(test.baseAddr, test.baseBit, test.width)

		if got != test.want {
			t.Errorf("[%d] got %v, want %v", i, got, test.want)
		}
	}
}

func TestMakeArrayNRegs(t *testing.T) {
	var tests = []struct {
		startAddr int64
		count     int64
		startBit  int64
		width     int64
		want      Access
	}{
		{0, 1, 0, 32,
			Access{
				Type:          "ArrayNRegs",
				RegCount:      1,
				RegWidth:      32,
				ItemCount:     1,
				ItemWidth:     32,
				StartAddr:     0,
				EndAddr:       0,
				StartBit:      0,
				EndBit:        31,
				StartRegWidth: 32,
				EndRegWidth:   32,
			},
		},
		{1, 4, 0, 5,
			Access{
				Type:          "ArrayNRegs",
				RegCount:      1,
				RegWidth:      32,
				ItemCount:     4,
				ItemWidth:     5,
				StartAddr:     1,
				EndAddr:       1,
				StartBit:      0,
				EndBit:        19,
				StartRegWidth: 20,
				EndRegWidth:   20,
			},
		},
		{1, 2, 8, 4,
			Access{
				Type:          "ArrayNRegs",
				RegCount:      1,
				RegWidth:      32,
				ItemCount:     2,
				ItemWidth:     4,
				StartAddr:     1,
				EndAddr:       1,
				StartBit:      8,
				EndBit:        15,
				StartRegWidth: 8,
				EndRegWidth:   8,
			},
		},
		{2, 2, 20, 23,
			Access{
				Type:          "ArrayNRegs",
				RegCount:      3,
				RegWidth:      32,
				ItemCount:     2,
				ItemWidth:     23,
				StartAddr:     2,
				EndAddr:       4,
				StartBit:      20,
				EndBit:        1,
				StartRegWidth: 12,
				EndRegWidth:   2,
			},
		},
		{3, 2, 20, 22,
			Access{
				Type:          "ArrayNRegs",
				RegCount:      2,
				RegWidth:      32,
				ItemCount:     2,
				ItemWidth:     22,
				StartAddr:     3,
				EndAddr:       4,
				StartBit:      20,
				EndBit:        31,
				StartRegWidth: 12,
				EndRegWidth:   32,
			},
		},
		// 2^53 + 1 rounds down when converted to float64.
		{0, 1<<53 + 1, 0, 1,
			Access{
				Type:          "ArrayNRegs",
				RegCount:      1<<48 + 1,
				RegWidth:      32,
				ItemCount:     1<<53 + 1,
				ItemWidth:     1,
				StartAddr:     0,
				EndAddr:       1 << 48,
				StartBit:      0,
				EndBit:        0,
				StartRegWidth: 32,
				EndRegWidth:   1,
			},
		},
		{0, math.MaxInt64, 2, 1,
			Access{
				Type:          "ArrayNRegs",
				RegCount:      1<<58 + 1,
				RegWidth:      32,
				ItemCount:     math.MaxInt64,
				ItemWidth:     1,
				StartAddr:     0,
				EndAddr:       1 << 58,
				StartBit:      2,
				EndBit:        0,
				StartRegWidth: 30,
				EndRegWidth:   1,
			},
		},
	}

	for i, test := range tests {
		got := MakeArrayNRegsAccess(test.count, test.startAddr, test.startBit, test.width)

		if got != test.want {
			t.Errorf("[%d] got %v, want %v", i, got, test.want)
		}
	}
}

func TestMakeArrayNInReg(t *testing.T) {
	var tests = []struct {
		startAddr int64
		count     int64
		width     int64
		want      Access
	}{
		{2, 4, 16,
			Access{
				Type:          "ArrayNInReg",
				RegCount:      2,
				RegWidth:      32,
				ItemCount:     4,
				ItemWidth:     16,
				StartAddr:     2,
				EndAddr:       3,
				StartBit:      0,
				EndBit:        31,
				StartRegWidth: 32,
				EndRegWidth:   32,
			},
		},
		{4, 8, 8,
			Access{
				Type:          "ArrayNInReg",
				RegCount:      2,
				RegWidth:      32,
				ItemCount:     8,
				ItemWidth:     8,
				StartAddr:     4,
				EndAddr:       5,
				StartBit:      0,
				EndBit:        31,
				StartRegWidth: 32,
				EndRegWidth:   32,
			},
		},
		{5, 12, 7,
			Access{
				Type:          "ArrayNInReg",
				RegCount:      3,
				RegWidth:      32,
				ItemCount:     12,
				ItemWidth:     7,
				StartAddr:     5,
				EndAddr:       7,
				StartBit:      0,
				EndBit:        27,
				StartRegWidth: 28,
				EndRegWidth:   28,
			},
		},
		{6, 50, 3,
			Access{
				Type:          "ArrayNInReg",
				RegCount:      5,
				RegWidth:      32,
				ItemCount:     50,
				ItemWidth:     3,
				StartAddr:     6,
				EndAddr:       10,
				StartBit:      0,
				EndBit:        29,
				StartRegWidth: 30,
				EndRegWidth:   30,
			},
		},
	}

	for i, test := range tests {
		got := MakeArrayNInRegAccess(test.count, test.startAddr, test.width)

		if got != test.want {
			t.Errorf("[%d] got %v, want %v", i, got, test.want)
		}
	}
}

func TestMakeArrayNInRegMInEndReg(t *testing.T) {
	var tests = []struct {
		startAddr int64
		count     int64
		width     int64
		want      Access
	}{
		{0, 2, 7,
			Access{
				Type:          "ArrayNInRegMInEndReg",
				RegCount:      1,
				RegWidth:      32,
				ItemCount:     2,
				ItemWidth:     7,
				StartAddr:     0,
				EndAddr:       0,
				StartBit:      0,
				EndBit:        13,
				StartRegWidth: 14,
				EndRegWidth:   14,
			},
		},
		{0, 5, 7,
			Access{
				Type:          "ArrayNInRegMInEndReg",
				RegCount:      2,
				RegWidth:      32,
				ItemCount:     5,
				ItemWidth:     7,
				StartAddr:     0,
				EndAddr:       1,
				StartBit:      0,
				EndBit:        6,
				StartRegWidth: 28,
				EndRegWidth:   7,
			},
		},
		{1, 66, 1,
			Access{
				Type:          "ArrayNInRegMInEndReg",
				RegCount:      3,
				RegWidth:      32,
				ItemCount:     66,
				ItemWidth:     1,
				StartAddr:     1,
				EndAddr:       3,
				StartBit:      0,
				EndBit:        1,
				StartRegWidth: 32,
				EndRegWidth:   2,
			},
		},
		// 2^53 + 1 rounds down when converted to float64.
		{0, 1<<53 + 1, 16,
			Access{
				Type:          "ArrayNInRegMInEndReg",
				RegCount:      1<<52 + 1,
				RegWidth:      32,
				ItemCount:     1<<53 + 1,
				ItemWidth:     16,
				StartAddr:     0,
				EndAddr:       1 << 52,
				StartBit:      0,
				EndBit:        15,
				StartRegWidth: 32,
				EndRegWidth:   16,
			},
		},
	}

	for i, test := range tests {
		got := MakeArrayNInRegMInEndRegAccess(test.count, test.startAddr, test.width)

		if got != test.want {
			t.Errorf("[%d] got %v, want %v", i, got, test.want)
		}
	}
}

func TestMakeArrayOneInNRegs(t *testing.T) {
	var tests = []struct {
		startAddr int64
		count     int64
		width     int64
		want      Access
	}{
		{0, 2, 33,
			Access{
				Type:          "ArrayOneInNRegs",
				RegCount:      4,
				RegWidth:      32,
				ItemCount:     2,
				ItemWidth:     33,
				StartAddr:     0,
				EndAddr:       3,
				StartBit:      0,
				EndBit:        0,
				StartRegWidth: 32,
				EndRegWidth:   1,
			},
		},
		{1, 3, 64,
			Access{
				Type:          "ArrayOneInNRegs",
				RegCount:      6,
				RegWidth:      32,
				ItemCount:     3,
				ItemWidth:     64,
				StartAddr:     1,
				EndAddr:       6,
				StartBit:      0,
				EndBit:        31,
				StartRegWidth: 32,
				EndRegWidth:   32,
			},
		},
	}

	for i, test := range tests {
		got := MakeArrayOneInNRegsAccess(test.count, test.startAddr, test.width)

		if got != test.want {
			t.Errorf("[%d] got %v, want %v", i, got, test.want)
		}
	}
}

func TestMakeArrayOneReg(t *testing.T) {
	var tests = []struct {
		itemCount int64
		addr      int64
		startBit  int64
		width     int64
		want      Access
	}{
		{7, 2, 0, 3,
			Access{
				Type:          "ArrayOneReg",
				RegCount:      1,
				RegWidth:      32,
				ItemCount:     7,
				ItemWidth:     3,
				StartAddr:     2,
				EndAddr:       2,
				StartBit:      0,
				EndBit:        20,
				StartRegWidth: 21,
				EndRegWidth:   21,
			},
		},
		{4, 5, 0, 8,
			Access{
				Type:          "ArrayOneReg",
				RegCount:      1,
				RegWidth:      32,
				ItemCount:     4,
				ItemWidth:     8,
				StartAddr:     5,
				EndAddr:       5,
				StartBit:      0,
				EndBit:        31,
				StartRegWidth: 32,
				EndRegWidth:   32,
			},
		},
	}

	for i, test := range tests {
		got := MakeArrayOneRegAccess(
			test.itemCount, test.addr, test.startBit, test.width,
		)

		if got != test.want {
			t.Errorf("[%d] got %v, want %v", i, got, test.want)
		}
	}
}

func TestMakeArrayOneInReg(t *testing.T) {
	var tests = []struct {
		itemCount int64
		addr      int64
		startBit  int64
		width     int64
		want      Access
	}{
		{7, 0, 0, 30,
			Access{
				Type:          "ArrayOneInReg",
				RegCount:      7,
				RegWidth:      32,
				ItemCount:     7,
				ItemWidth:     30,
				StartAddr:     0,
				EndAddr:       6,
				StartBit:      0,
				EndBit:        29,
				StartRegWidth: 30,
				EndRegWidth:   30,
			},
		},
		{3, 45, 5, 21,
			Access{
				Type:          "ArrayOneInReg",
				RegCount:      3,
				RegWidth:      32,
				ItemCount:     3,
				ItemWidth:     21,
				StartAddr:     45,
				EndAddr:       47,
				StartBit:      5,
				EndBit:        25,
				StartRegWidth: 21,
				EndRegWidth:   21,
			},
		},
	}

	for i, test := range tests {
		got := MakeArrayOneInRegAccess(
			test.itemCount, test.addr, test.startBit, test.width,
		)

		if got != test.want {
			t.Errorf("[%d] got %v, want %v", i, got, test.want)
		}
	}
}

func TestAccessConstructorPanics(t *testing.T) {
	tests := []struct {
		name string
		call func()
		want string
	}{
		{
			name: "SingleOneReg",
			call: func() { MakeSingleOneRegAccess(0, 31, 2) },
			want: "cannot make SingleOneReg, startBit + width > busWidth, (31 + 2 > 32)",
		},
		{
			name: "SingleNRegs/negative start bit",
			call: func() { MakeSingleNRegsAccess(0, -1, 64) },
			want: "invalid startBit -1 for busWidth 32",
		},
		{
			name: "SingleNRegs/start bit outside register",
			call: func() { MakeSingleNRegsAccess(0, 32, 64) },
			want: "invalid startBit 32 for busWidth 32",
		},
		{
			name: "SingleNRegs/exact fit in first register",
			call: func() { MakeSingleNRegsAccess(0, 8, 24) },
			want: "item fits in one register, use SingleOneReg",
		},
		{
			name: "ArrayOneReg",
			call: func() { MakeArrayOneRegAccess(4, 0, 1, 8) },
			want: "cannot make ArrayOneReg, startBit + (width * itemCount) > busWidth, (1 + (8 * 4) > 32)",
		},
		{
			name: "ArrayOneInReg",
			call: func() { MakeArrayOneInRegAccess(3, 0, 8, 25) },
			want: "cannot make ArrayOneInReg, startBit + width > busWidth, (8 + 25 > 32)",
		},
		{
			name: "ArrayNInReg",
			call: func() { MakeArrayNInRegAccess(5, 0, 8) },
			want: "cannot make ArrayNInReg, itemCount % itemsInReg != 0, 5 % 4 != 0",
		},
		{
			name: "ArrayNInRegMInEndReg",
			call: func() { MakeArrayNInRegMInEndRegAccess(8, 0, 8) },
			want: "itemsInEndReg = 0, use ArrayNInReg",
		},
		{
			name: "ArrayOneInNRegs",
			call: func() { MakeArrayOneInNRegsAccess(2, 0, 32) },
			want: "width <= busWidth, 32 <= 32",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			defer func() {
				if got := recover(); got != test.want {
					t.Errorf("got panic %v, want %q", got, test.want)
				}
			}()

			test.call()
		})
	}
}

func TestAccessSharesReg(t *testing.T) {
	accesses := func(addr int64) []Access {
		return []Access{
			MakeSingleOneRegAccess(addr, 0, 8),
			MakeSingleNRegsAccess(addr, 8, 60),
			MakeArrayOneRegAccess(3, addr, 8, 4),
			MakeArrayOneInRegAccess(3, addr, 8, 4),
			MakeArrayNRegsAccess(5, addr, 4, 14),
			MakeArrayNInRegAccess(8, addr, 15),
			MakeArrayNInRegMInEndRegAccess(5, addr, 15),
			MakeArrayOneInNRegsAccess(3, addr, 33),
		}
	}

	check := func(a, b Access, want bool) {
		t.Helper()
		if got := a.SharesReg(b); got != want {
			t.Errorf("%+v.SharesReg(%+v) = %t, want %t", a, b, got, want)
		}
		if got := b.SharesReg(a); got != want {
			t.Errorf("%+v.SharesReg(%+v) = %t, want %t", b, a, got, want)
		}
	}

	for _, a := range accesses(0) {
		// Starting anywhere in a shares a register, even with disjoint bits.
		for addr := range a.RegCount {
			for _, b := range accesses(addr) {
				check(a, b, true)
			}
		}
		for _, b := range accesses(a.EndAddr + 1) {
			check(a, b, false)
		}

		check(a, Access{}, false)
		check(a, MakeSingleOneRegAccess(0, 0, 0), false)
	}

	// Each array occupies registers 4 through 6 and leaves bit 31 of
	// register 6 unused. A single access there still shares the register.
	for _, array := range []Access{
		MakeArrayOneInRegAccess(3, 4, 0, 8),
		MakeArrayNRegsAccess(5, 4, 0, 14),
		MakeArrayNInRegAccess(6, 4, 15),
		MakeArrayNInRegMInEndRegAccess(5, 4, 15),
		MakeArrayOneInNRegsAccess(1, 4, 65),
	} {
		check(array, MakeSingleOneRegAccess(6, 31, 1), true)
		check(array, MakeSingleNRegsAccess(6, 31, 2), true)
		check(array, MakeSingleOneRegAccess(7, 0, 1), false)
	}
}

func TestAccessOverlaps(t *testing.T) {
	check := func(a, b Access, want bool) {
		t.Helper()
		if got := a.Overlaps(b); got != want {
			t.Errorf("%+v.Overlaps(%+v) = %t, want %t", a, b, got, want)
		}
		if got := b.Overlaps(a); got != want {
			t.Errorf("%+v.Overlaps(%+v) = %t, want %t", b, a, got, want)
		}
	}

	// All eight access types below use bit 0 in every occupied register.
	accesses := func(addr int64) []Access {
		return []Access{
			MakeSingleOneRegAccess(addr, 0, 8),
			MakeSingleNRegsAccess(addr, 0, 72),
			MakeArrayOneRegAccess(3, addr, 0, 8),
			MakeArrayOneInRegAccess(3, addr, 0, 8),
			MakeArrayNRegsAccess(5, addr, 0, 14),
			MakeArrayNInRegAccess(6, addr, 15),
			MakeArrayNInRegMInEndRegAccess(5, addr, 15),
			MakeArrayOneInNRegsAccess(3, addr, 33),
		}
	}

	for _, a := range accesses(4) {
		for addr := a.StartAddr; addr <= a.EndAddr; addr++ {
			for _, b := range accesses(addr) {
				check(a, b, true)
			}
		}
		for _, b := range accesses(a.EndAddr + 1) {
			check(a, b, false)
		}
	}

	t.Run("single field occupies bits 4 through 11", func(t *testing.T) {
		field := MakeSingleOneRegAccess(4, 4, 8)
		check(field, MakeSingleOneRegAccess(4, 3, 1), false)
		check(field, MakeSingleOneRegAccess(4, 4, 1), true)
		check(field, MakeSingleOneRegAccess(4, 11, 1), true)
		check(field, MakeSingleOneRegAccess(4, 12, 1), false)
	})

	t.Run("three 4-bit items occupy bits 2 through 13", func(t *testing.T) {
		array := MakeArrayOneRegAccess(3, 4, 2, 4)
		check(array, MakeSingleOneRegAccess(4, 13, 1), true)
		check(array, MakeSingleOneRegAccess(4, 14, 1), false)
	})

	t.Run("wide field ends at bit 3 of its third register", func(t *testing.T) {
		field := MakeSingleNRegsAccess(4, 8, 60)
		check(field, MakeSingleOneRegAccess(6, 3, 1), true)
		check(field, MakeSingleOneRegAccess(6, 4, 1), false)
	})

	t.Run("packed array leaves two padding bits in every register", func(t *testing.T) {
		array := MakeArrayNInRegAccess(8, 4, 15)
		check(array, MakeArrayOneInRegAccess(4, 4, 30, 2), false)
		check(array, MakeSingleOneRegAccess(5, 29, 1), true)
	})

	t.Run("last register holds only one of five 15-bit items", func(t *testing.T) {
		array := MakeArrayNInRegMInEndRegAccess(5, 4, 15)
		check(array, MakeSingleOneRegAccess(5, 15, 1), true)
		check(array, MakeSingleOneRegAccess(6, 14, 1), true)
		check(array, MakeSingleOneRegAccess(6, 15, 1), false)
	})

	t.Run("each 33-bit item uses only bit 0 of its second register", func(t *testing.T) {
		array := MakeArrayOneInNRegsAccess(3, 4, 33)
		check(array, MakeSingleOneRegAccess(5, 0, 1), true)
		check(array, MakeSingleOneRegAccess(5, 1, 1), false)
		check(array, MakeSingleOneRegAccess(6, 1, 1), true)
	})

	t.Run("empty accesses occupy no bits", func(t *testing.T) {
		field := MakeSingleOneRegAccess(0, 0, 1)
		check(field, Access{}, false)
		check(field, MakeSingleOneRegAccess(0, 0, 0), false)
	})
}

func TestAccessFirstOverlap(t *testing.T) {
	tests := []struct {
		name     string
		a, b     Access
		wantAddr int64
		wantBits SingleRange
	}{
		{
			"fields share bits 6 through 9",
			MakeSingleOneRegAccess(4, 2, 8),
			MakeSingleOneRegAccess(4, 6, 8),
			4, SingleRange{Start: 6, End: 9},
		},
		{
			"first shared bit is in the second register",
			MakeSingleNRegsAccess(4, 8, 60),
			MakeArrayOneInRegAccess(3, 4, 0, 8),
			5, SingleRange{Start: 0, End: 7},
		},
		{
			"packed array ends at bit 9 of its third register",
			MakeArrayNRegsAccess(5, 4, 4, 14),
			MakeSingleOneRegAccess(6, 8, 8),
			6, SingleRange{Start: 8, End: 9},
		},
		{
			"skip padding at the end of the first 33-bit item",
			MakeArrayOneInNRegsAccess(3, 4, 33),
			MakeArrayOneInRegAccess(3, 5, 1, 1),
			6, SingleRange{Start: 1, End: 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			addr, bits, ok := tt.a.FirstOverlap(tt.b)
			if !ok || addr != tt.wantAddr || bits != tt.wantBits {
				t.Errorf("FirstOverlap() = %d, %s, %t, want %d, %s, true", addr, bits, ok, tt.wantAddr, tt.wantBits)
			}
		})
	}
}
