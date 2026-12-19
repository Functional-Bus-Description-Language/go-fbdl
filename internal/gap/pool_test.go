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
}
