package gap

import "testing"

func TestGetSingle(t *testing.T) {
	tests := []struct {
		available Type
		required  Type
		want      bool
	}{
		{ReadOnly, ReadOnly, true},
		{ReadOnly, WriteOnly, false},
		{ReadOnly, ReadWrite, false},
		{WriteOnly, ReadOnly, false},
		{WriteOnly, WriteOnly, true},
		{WriteOnly, ReadWrite, false},
		{ReadWrite, ReadOnly, true},
		{ReadWrite, WriteOnly, true},
		{ReadWrite, ReadWrite, true},
		{ReadWrite, 0, false},
		{0, ReadOnly, false},
	}

	for _, test := range tests {
		var pool Pool
		single := Single{Addr: 1, StartBit: 24, EndBit: 31, Type: test.available}
		pool.Add(single)

		got, ok := pool.GetSingle(8, test.required)
		if ok != test.want || (ok && got != single) {
			t.Errorf("gap %+v, required %d: got (%+v, %t), want match %t",
				single, test.required, got, ok, test.want)
		}
	}

	var pool Pool
	pool.Add(Array{StartAddr: 1, EndAddr: 3, StartBit: 24, EndBit: 31, Type: ReadOnly})
	first := Single{Addr: 1, StartBit: 24, EndBit: 31, Type: ReadOnly}
	if got, ok := pool.GetSingle(8, ReadOnly); !ok || got != first {
		t.Errorf("first gap = %+v, want %+v", got, first)
	}
	last := Single{Addr: 3, StartBit: 24, EndBit: 31, Type: ReadOnly}
	if got, ok := pool.GetTrailingSingle(3, 31, 8, ReadOnly); !ok || got != last {
		t.Errorf("last gap = %+v, want %+v", got, last)
	}
	middle := Single{Addr: 2, StartBit: 24, EndBit: 31, Type: ReadOnly}
	if got, ok := pool.GetSingle(8, ReadOnly); !ok || got != middle {
		t.Errorf("middle gap = %+v, want %+v", got, middle)
	}
}

func TestGetArray(t *testing.T) {
	var pool Pool
	narrow := Array{StartAddr: 1, EndAddr: 3, StartBit: 28, EndBit: 31, Type: ReadOnly}
	wide := Array{StartAddr: 4, EndAddr: 7, StartBit: 24, EndBit: 31, Type: ReadWrite}
	once := Array{StartAddr: 8, EndAddr: 10, StartBit: 30, EndBit: 31, Type: WriteOnly}
	pool.Add(narrow)
	pool.Add(wide)
	pool.Add(once)

	if _, ok := pool.GetArray(5, 1, ReadOnly); ok {
		t.Error("combined independent gaps")
	}
	if got, ok := pool.GetArray(3, 2, ReadOnly); !ok || got != narrow {
		t.Errorf("readable gap = %+v, want %+v", got, narrow)
	}
	first := wide
	first.EndAddr = 6
	if got, ok := pool.GetArray(3, 6, ReadWrite); !ok || got != first {
		t.Errorf("read/write gap = %+v, want %+v", got, first)
	}
	last := Single{Addr: 7, StartBit: 24, EndBit: 31, Type: ReadWrite}
	if got, ok := pool.GetSingle(8, ReadWrite); !ok || got != last {
		t.Errorf("remaining register = %+v, want %+v", got, last)
	}
	if got, ok := pool.GetArray(3, 2, WriteOnly); !ok || got != once {
		t.Errorf("write-only gap = %+v, want %+v", got, once)
	}
	if len(pool.singles) != 0 || len(pool.arrays) != 0 {
		t.Errorf("unexpected remaining gaps: %+v", pool)
	}
}

func TestRepeatedSingles(t *testing.T) {
	var pool Pool
	first := Single{Addr: 3, StartBit: 16, EndBit: 31, Type: ReadOnly}
	pool.AddSingles(first, 3, 3)
	if _, ok := pool.GetArray(2, 1, ReadOnly); ok {
		t.Error("nonconsecutive gaps must not form an array")
	}
	if got, ok := pool.GetSingle(16, ReadOnly); !ok || got != first {
		t.Errorf("first gap = %+v, want %+v", got, first)
	}
	if _, ok := pool.GetTrailingSingle(9, 31, 16, ReadWrite); ok {
		t.Error("used read-only gap for writing")
	}
	if got, ok := pool.GetTrailingSingle(9, 31, 16, ReadOnly); !ok || got.Addr != 9 {
		t.Errorf("last gap = %+v, want address 9", got)
	}
	if got, ok := pool.GetSingle(16, ReadOnly); !ok || got.Addr != 6 {
		t.Errorf("middle gap = %+v, want address 6", got)
	}
	if _, ok := pool.GetSingle(1, ReadOnly); ok {
		t.Error("unexpected gap after consuming all three singles")
	}
}
