package check

import (
	"testing"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"
)

func TestBlockAddressSpaces(t *testing.T) {
	tests := []struct {
		name    string
		bus     fn.Block
		wantErr string
	}{
		{
			name: "block array overlaps a sibling at its last address",
			bus: fn.Block{
				Func:      fn.Func{Name: "main"},
				Sizes:     types.Sizes{Aligned: 32},
				AddrSpace: types.SingleRange{Start: 0, End: 31},
				Subblocks: []*fn.Block{
					{Func: fn.Func{Name: "other"}, AddrSpace: types.SingleRange{Start: 11, End: 14}},
					{Func: fn.Func{Name: "early"}, AddrSpace: types.SingleRange{Start: 1, End: 3}},
					{
						Func:      fn.Func{Name: "devices", IsArray: true, Count: 2},
						AddrSpace: types.SingleRange{Start: 4, End: 11},
						Sizes:     types.Sizes{Aligned: 4},
					},
				},
			},
			wantErr: `address spaces of 'main.devices' (4:11) and 'main.other' (11:14) overlap`,
		},
		{
			name: "nested siblings sharing their start address",
			bus: fn.Block{
				Func:      fn.Func{Name: "main"},
				Sizes:     types.Sizes{Aligned: 32},
				AddrSpace: types.SingleRange{Start: 0, End: 31},
				Subblocks: []*fn.Block{{
					Func:      fn.Func{Name: "bridge"},
					Sizes:     types.Sizes{Aligned: 16},
					AddrSpace: types.SingleRange{Start: 8, End: 23},
					Subblocks: []*fn.Block{
						{Func: fn.Func{Name: "left"}, AddrSpace: types.SingleRange{Start: 1, End: 12}},
						{Func: fn.Func{Name: "right"}, AddrSpace: types.SingleRange{Start: 1, End: 4}},
					},
				}},
			},
			wantErr: `address spaces of 'main.bridge.right' (1:4) and 'main.bridge.left' (1:12) overlap`,
		},
		{
			name: "nested block extends into the next parent instance",
			bus: fn.Block{
				Func:      fn.Func{Name: "main"},
				Sizes:     types.Sizes{Aligned: 32},
				AddrSpace: types.SingleRange{Start: 0, End: 31},
				Subblocks: []*fn.Block{{
					Func:      fn.Func{Name: "bridge", IsArray: true, Count: 2},
					Sizes:     types.Sizes{Aligned: 8},
					AddrSpace: types.SingleRange{Start: 4, End: 19},
					Subblocks: []*fn.Block{{
						Func:      fn.Func{Name: "child"},
						AddrSpace: types.SingleRange{Start: 6, End: 8},
					}},
				}},
			},
			wantErr: `'main.bridge.child' address space (6:8) is outside parent block 'main.bridge' (0:7)`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Bus(&tt.bus)
			if err == nil {
				t.Fatalf(
					"%s:\n\nBus() returned nil, want error %q",
					tt.name, tt.wantErr,
				)
			}
			if gotErr := err.Error(); gotErr != tt.wantErr {
				t.Errorf(
					"\n\n%s\n\ngot  = %q\nwant = %q",
					tt.name, gotErr, tt.wantErr,
				)
			}
		})
	}
}
