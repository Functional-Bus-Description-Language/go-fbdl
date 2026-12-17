package check

import (
	"testing"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"
)

func TestStaticReadValue(t *testing.T) {
	types.Init(32)

	low := &fn.Static{Func: fn.Func{Name: "low"}, Access: types.MakeSingleOneRegAccess(3, 0, 8)}
	high := &fn.Static{Func: fn.Func{Name: "high"}, Access: types.MakeSingleOneRegAccess(3, 8, 8)}
	next := &fn.Static{Func: fn.Func{Name: "next"}, Access: types.MakeSingleOneRegAccess(4, 0, 8)}
	zero := &fn.Static{Func: fn.Func{Name: "zero"}, Access: low.Access, ReadValue: `b"00000000"`}
	top := &fn.Static{Func: fn.Func{Name: "top"}, Access: types.MakeSingleOneRegAccess(3, 16, 8), ReadValue: `x"FF"`}
	wide := &fn.Static{Func: fn.Func{Name: "wide"}, Access: types.MakeSingleNRegsAccess(2, 0, 40), ReadValue: `x"0000000001"`}

	tests := []struct {
		name    string
		statics []*fn.Static
		groups  []*fn.Group
		want    string
	}{
		{
			name:    "shared register without read-value",
			statics: []*fn.Static{low, high},
		},
		{
			name:    "read-value set to zero on the second static",
			statics: []*fn.Static{high, zero},
			want:    "'main.high' and 'main.zero' cannot share register 3 because at least one has 'read-value' set, put them in the same group if this is intended",
		},
		{
			name:    "separate registers",
			statics: []*fn.Static{zero, next},
		},
		{
			name: "same group",
			groups: []*fn.Group{
				{Func: fn.Func{Name: "g"}, Statics: []*fn.Static{zero, high}},
			},
		},
		{
			name:    "grouped and ungrouped statics share the last register",
			statics: []*fn.Static{high},
			groups: []*fn.Group{
				{Func: fn.Func{Name: "g"}, Statics: []*fn.Static{wide}},
			},
			want: "'main.g.wide' and 'main.high' cannot share register 3 because at least one has 'read-value' set, put them in the same group if this is intended",
		},
		{
			name: "same group exception does not extend to another group",
			groups: []*fn.Group{
				{Func: fn.Func{Name: "a"}, Statics: []*fn.Static{zero, high}},
				{Func: fn.Func{Name: "b"}, Statics: []*fn.Static{top}},
			},
			want: "'main.a.zero' and 'main.b.top' cannot share register 3 because at least one has 'read-value' set, put them in the same group if this is intended",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			block := fn.Block{
				Func:      fn.Func{Name: "main"},
				AddrSpace: types.SingleRange{Start: 0, End: 4},
				Statics:   tt.statics,
				Groups:    tt.groups,
			}

			err := Bus(&block)
			if tt.want == "" {
				if err != nil {
					t.Errorf("Bus() = %v, want nil", err)
				}
			} else if err == nil || err.Error() != tt.want {
				t.Errorf("Bus() = %v, want %q", err, tt.want)
			}
		})
	}
}
