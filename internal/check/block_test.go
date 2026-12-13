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
				AddrSpace: types.SingleRange{Start: 0, End: 31},
				Subblocks: []*fn.Block{{
					Func:      fn.Func{Name: "bridge"},
					AddrSpace: types.SingleRange{Start: 8, End: 23},
					Subblocks: []*fn.Block{
						{Func: fn.Func{Name: "left"}, AddrSpace: types.SingleRange{Start: 9, End: 20}},
						{Func: fn.Func{Name: "right"}, AddrSpace: types.SingleRange{Start: 9, End: 12}},
					},
				}},
			},
			wantErr: `address spaces of 'main.bridge.right' (9:12) and 'main.bridge.left' (9:20) overlap`,
		},
		{
			name: "nested block extends beyond its parent",
			bus: fn.Block{
				Func:      fn.Func{Name: "main"},
				AddrSpace: types.SingleRange{Start: 0, End: 31},
				Subblocks: []*fn.Block{{
					Func:      fn.Func{Name: "bridge"},
					AddrSpace: types.SingleRange{Start: 8, End: 23},
					Subblocks: []*fn.Block{{
						Func:      fn.Func{Name: "child"},
						AddrSpace: types.SingleRange{Start: 20, End: 24},
					}},
				}},
			},
			wantErr: `'main.bridge.child' address space (20:24) is outside parent block 'main.bridge' (8:23)`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := checkBlockAddrSpaces(&tt.bus)
			if err == nil {
				t.Fatalf(
					"%s:\n\ncheckBlockAddrSpaces() returned nil, want error %q",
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
