package check

import (
	"testing"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"
)

func TestStatusReadValue(t *testing.T) {
	types.Init(32)

	low := types.MakeSingleOneRegAccess(3, 0, 8)
	high := types.MakeSingleOneRegAccess(3, 8, 8)
	once := &fn.Status{Func: fn.Func{Name: "once"}, Access: low, ReadValue: `x"00"`}
	regular := &fn.Status{Func: fn.Func{Name: "regular"}, Access: high}
	wide := &fn.Status{Func: fn.Func{Name: "wide"}, Access: types.MakeSingleNRegsAccess(2, 0, 40), ReadValue: `x"0000000001"`}
	array := &fn.Status{Func: fn.Func{Name: "array", IsArray: true, Count: 3}, Access: types.MakeArrayOneInRegAccess(3, 2, 0, 8), ReadValue: `x"01"`}
	cfg := &fn.Config{Func: fn.Func{Name: "cfg"}, Access: high}
	param := &fn.Param{Func: fn.Func{Name: "arg"}, Access: high}
	ret := &fn.Return{Func: fn.Func{Name: "result"}, Access: high}
	addr := int64(3)
	nextAddr := int64(4)

	tests := []struct {
		name  string
		block fn.Block
		want  string
	}{
		{
			name:  "zero read-value on second status",
			block: fn.Block{Statuses: []*fn.Status{regular, once}},
			want:  "status 'main.once' cannot share register 3 with 'main.regular' because it has 'read-value' set",
		},
		{
			name:  "config in last register of wide status",
			block: fn.Block{Statuses: []*fn.Status{wide}, Configs: []*fn.Config{cfg}},
			want:  "status 'main.wide' cannot share register 3 with 'main.cfg' because it has 'read-value' set",
		},
		{
			name: "static in middle register of array",
			block: fn.Block{
				Statuses: []*fn.Status{array},
				Statics:  []*fn.Static{{Func: fn.Func{Name: "fixed"}, Access: high}},
			},
			want: "status 'main.array' cannot share register 3 with 'main.fixed' because it has 'read-value' set",
		},
		{
			name: "mask in another group",
			block: fn.Block{Groups: []*fn.Group{
				{Func: fn.Func{Name: "a"}, Statuses: []*fn.Status{once}},
				{Func: fn.Func{Name: "b"}, Masks: []*fn.Mask{{Func: fn.Func{Name: "mask"}, Access: high}}},
			}},
			want: "status 'main.a.once' cannot share register 3 with 'main.b.mask' because it has 'read-value' set",
		},
		{
			name: "IRQ",
			block: fn.Block{
				Statuses: []*fn.Status{once},
				Irqs:     []*fn.Irq{{Func: fn.Func{Name: "irq"}, Access: types.MakeSingleOneRegAccess(3, 8, 1)}},
			},
			want: "status 'main.once' cannot share register 3 with 'main.irq' because it has 'read-value' set",
		},
		{
			name: "IRQ enable",
			block: fn.Block{
				Statuses: []*fn.Status{once},
				Irqs:     []*fn.Irq{{Func: fn.Func{Name: "irq"}, OutTrigger: "Edge", AddEnable: true, EnableAccess: types.MakeSingleOneRegAccess(3, 8, 1)}},
			},
			want: "status 'main.once' cannot share register 3 with 'main.irq.enable' because it has 'read-value' set",
		},
		{
			name: "procedure return",
			block: fn.Block{
				Statuses: []*fn.Status{once},
				Procs:    []*fn.Proc{{Func: fn.Func{Name: "p"}, Returns: []*fn.Return{ret}, ExitAddr: &addr}},
			},
			want: "status 'main.once' cannot share register 3 with 'main.p.result' because it has 'read-value' set",
		},
		{
			name: "stream return",
			block: fn.Block{
				Statuses: []*fn.Status{once},
				Streams:  []*fn.Stream{{Func: fn.Func{Name: "s"}, Returns: []*fn.Return{ret}, StbAddr: addr}},
			},
			want: "status 'main.once' cannot share register 3 with 'main.s.result' because it has 'read-value' set",
		},
		{
			name: "procedure exit on parameter register",
			block: fn.Block{
				Statuses: []*fn.Status{once},
				Procs:    []*fn.Proc{{Func: fn.Func{Name: "p"}, Params: []*fn.Param{param}, CallAddr: &addr, ExitAddr: &addr}},
			},
			want: "status 'main.once' cannot share register 3 with 'main.p.exit' because it has 'read-value' set",
		},
		{
			name: "procedure exit in a different register",
			block: fn.Block{
				Statuses: []*fn.Status{once},
				Procs: []*fn.Proc{{
					Func:     fn.Func{Name: "p"},
					Params:   []*fn.Param{{Func: fn.Func{Name: "arg"}, Access: types.MakeSingleNRegsAccess(3, 8, 32)}},
					CallAddr: &nextAddr, ExitAddr: &nextAddr,
				}},
			},
		},
		{
			name: "write-only procedure parameter",
			block: fn.Block{
				Statuses: []*fn.Status{once},
				Procs:    []*fn.Proc{{Func: fn.Func{Name: "p"}, Params: []*fn.Param{param}, CallAddr: &addr}},
			},
		},
		{
			name: "write-only stream parameter",
			block: fn.Block{
				Statuses: []*fn.Status{once},
				Streams:  []*fn.Stream{{Func: fn.Func{Name: "s"}, Params: []*fn.Param{param}, StbAddr: addr}},
			},
		},
		{
			name: "same group",
			block: fn.Block{Groups: []*fn.Group{
				{Func: fn.Func{Name: "g"}, Statuses: []*fn.Status{once, regular}},
			}},
		},
		{
			name: "same group still requires disjoint bits",
			block: fn.Block{Groups: []*fn.Group{
				{Func: fn.Func{Name: "g"}, Statuses: []*fn.Status{once, wide}},
			}},
			want: "accesses of 'main.g.wide' and 'main.g.once' overlap at register 3, bits 0:7",
		},
		{
			name: "grouped and ungrouped statuses with read-value",
			block: fn.Block{
				Statuses: []*fn.Status{once},
				Groups: []*fn.Group{{
					Func:     fn.Func{Name: "g"},
					Statuses: []*fn.Status{{Func: fn.Func{Name: "other"}, Access: high, ReadValue: `x"FF"`}},
				}},
			},
			want: "status 'main.once' cannot share register 3 with 'main.g.other' because it has 'read-value' set",
		},
		{
			name: "separate registers",
			block: fn.Block{
				Statuses: []*fn.Status{once, {Func: fn.Func{Name: "next"}, Access: types.MakeSingleOneRegAccess(4, 0, 8)}},
			},
		},
		{
			name: "no read-value",
			block: fn.Block{
				Statuses: []*fn.Status{regular, {Func: fn.Func{Name: "low"}, Access: low}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.block.Name = "main"
			tt.block.AddrSpace = types.SingleRange{Start: 0, End: 4}
			err := Bus(&tt.block)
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
