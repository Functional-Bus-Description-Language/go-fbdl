package check

import (
	"fmt"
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

func TestConfigMaskOverlap(t *testing.T) {
	types.Init(32)

	// Each config ends in register 6, occupying bits 0 through EndBit there.
	configs := []types.Access{
		types.MakeSingleOneRegAccess(6, 0, 8),
		types.MakeSingleNRegsAccess(5, 0, 44),
		types.MakeArrayOneRegAccess(3, 6, 0, 5),
		types.MakeArrayOneInRegAccess(3, 4, 0, 20),
		types.MakeArrayNRegsAccess(6, 4, 0, 14),
		types.MakeArrayNInRegAccess(6, 4, 15),
		types.MakeArrayNInRegMInEndRegAccess(5, 4, 15),
		types.MakeArrayOneInNRegsAccess(2, 3, 40),
	}

	// Each mask starts in register 6 and covers every config's last bit.
	masks := []types.Access{
		types.MakeSingleOneRegAccess(6, 7, 25),
		types.MakeSingleNRegsAccess(6, 5, 40),
		types.MakeArrayOneRegAccess(4, 6, 3, 7),
		types.MakeArrayOneInRegAccess(3, 6, 2, 28),
		types.MakeArrayNRegsAccess(4, 6, 1, 14),
		types.MakeArrayNInRegAccess(6, 6, 15),
		types.MakeArrayNInRegMInEndRegAccess(5, 6, 15),
		types.MakeArrayOneInNRegsAccess(2, 6, 33),
	}

	for ic, cfg := range configs {
		for im, mask := range masks {
			t.Run(cfg.Type+"/"+mask.Type, func(t *testing.T) {
				block := fn.Block{
					Func:      fn.Func{Name: "main"},
					AddrSpace: types.SingleRange{Start: 0, End: mask.EndAddr},
					Configs: []*fn.Config{{
						Func:   fn.Func{Name: "cfg"},
						Access: cfg,
					}},
					Masks: []*fn.Mask{{
						Func:   fn.Func{Name: "mask"},
						Access: mask,
					}},
				}

				want := fmt.Sprintf("accesses of 'main.cfg' and 'main.mask' overlap at register 6, bits %d:%d",
					mask.StartBit, cfg.EndBit)
				err := Bus(&block)
				if err == nil || err.Error() != want {
					t.Errorf("%d, %d:\ngot: %v\nwant: %q", ic, im, err, want)
				}
			})
		}
	}
}
