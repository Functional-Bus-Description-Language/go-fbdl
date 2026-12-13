package check

import (
	"testing"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"
)

func TestConfigStatusOverlap(t *testing.T) {
	types.Init(32)

	tests := []struct {
		name         string
		configAccess types.Access
		statusAccess types.Access
		want         string
	}{
		{
			name:         "shared bit in the same register",
			configAccess: types.MakeSingleOneRegAccess(3, 0, 4),
			statusAccess: types.MakeSingleOneRegAccess(3, 3, 4),
			want:         "accesses of 'main.cfg' and 'main.status' overlap at register 3, bits 3:3",
		},
		{
			name:         "shared bits in the same register",
			configAccess: types.MakeSingleOneRegAccess(3, 2, 8),
			statusAccess: types.MakeSingleOneRegAccess(3, 6, 8),
			want:         "accesses of 'main.cfg' and 'main.status' overlap at register 3, bits 6:9",
		},
		{
			name:         "shared bit in the last register of a multi-register access",
			configAccess: types.MakeSingleNRegsAccess(3, 30, 4),
			statusAccess: types.MakeSingleOneRegAccess(4, 1, 4),
			want:         "accesses of 'main.cfg' and 'main.status' overlap at register 4, bits 1:1",
		},
		{
			name:         "shared bits with an array packed into one register",
			configAccess: types.MakeArrayOneRegAccess(3, 3, 0, 5),
			statusAccess: types.MakeSingleOneRegAccess(3, 12, 5),
			want:         "accesses of 'main.cfg' and 'main.status' overlap at register 3, bits 12:14",
		},
		{
			name:         "shared bit in the middle register of a packed array",
			configAccess: types.MakeArrayNInRegAccess(6, 3, 15),
			statusAccess: types.MakeSingleOneRegAccess(4, 29, 2),
			want:         "accesses of 'main.cfg' and 'main.status' overlap at register 4, bits 29:29",
		},
		{
			name:         "shared bits in the partially filled last register of a packed array",
			configAccess: types.MakeArrayNInRegMInEndRegAccess(5, 3, 15),
			statusAccess: types.MakeSingleOneRegAccess(5, 13, 4),
			want:         "accesses of 'main.cfg' and 'main.status' overlap at register 5, bits 13:14",
		},
		{
			name:         "wide array occupies the next register after padding",
			configAccess: types.MakeArrayOneInRegAccess(3, 4, 1, 1),
			statusAccess: types.MakeArrayOneInNRegsAccess(3, 3, 33),
			want:         "accesses of 'main.status' and 'main.cfg' overlap at register 5, bits 1:1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			block := fn.Block{
				Func:      fn.Func{Name: "main"},
				AddrSpace: types.SingleRange{Start: 0, End: max(tt.configAccess.EndAddr, tt.statusAccess.EndAddr)},
				Configs: []*fn.Config{{
					Func:   fn.Func{Name: "cfg"},
					Access: tt.configAccess,
				}},
				Statuses: []*fn.Status{{
					Func:   fn.Func{Name: "status"},
					Access: tt.statusAccess,
				}},
			}

			err := Bus(&block)
			if err == nil || err.Error() != tt.want {
				t.Errorf("Bus() = %v, want %q", err, tt.want)
			}
		})
	}
}
