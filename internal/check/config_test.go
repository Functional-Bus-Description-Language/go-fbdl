package check

import (
	"testing"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"
)

func TestStandaloneConfigRegisterSharing(t *testing.T) {
	types.Init(32)

	// Use disjoint bits so only sharing the register can cause a collision.
	previousAddr := int64(2)
	addr := int64(3)
	low := types.MakeSingleOneRegAccess(addr, 0, 8)
	high := types.MakeSingleOneRegAccess(addr, 8, 8)
	irqBit := types.MakeSingleOneRegAccess(addr, 8, 1)

	cfg := &fn.Config{Func: fn.Func{Name: "cfg"}, Access: low}
	other := &fn.Config{Func: fn.Func{Name: "other"}, Access: high}
	mask := &fn.Mask{Func: fn.Func{Name: "mask"}, Access: high}
	param := &fn.Param{Func: fn.Func{Name: "arg"}, Access: high}
	enabledIRQ := &fn.Irq{
		Func:         fn.Func{Name: "irq"},
		OutTrigger:   "Edge",
		AddEnable:    true,
		EnableAccess: irqBit,
	}
	explicitIRQ := &fn.Irq{
		Func:       fn.Func{Name: "irq"},
		OutTrigger: "Level",
		Clear:      "Explicit",
		Access:     irqBit,
		ClearAddr:  &addr,
	}

	// Each case describes the entire block. Omit want for a legal placement.
	tests := []struct {
		name  string
		block fn.Block
		want  string
	}{
		{
			name:  "another config",
			block: fn.Block{Configs: []*fn.Config{cfg, other}},
			want:  "config 'main.cfg' cannot share register 3 with 'main.other' because both are writable",
		},
		{
			name: "mask",
			block: fn.Block{
				Configs: []*fn.Config{cfg},
				Masks:   []*fn.Mask{mask},
			},
			want: "config 'main.cfg' cannot share register 3 with 'main.mask' because both are writable",
		},
		{
			name: "IRQ enable",
			block: fn.Block{
				Configs: []*fn.Config{cfg},
				Irqs:    []*fn.Irq{enabledIRQ},
			},
			want: "config 'main.cfg' cannot share register 3 with 'main.irq.enable' because both are writable",
		},
		{
			name: "explicit IRQ clear on the flag register",
			block: fn.Block{
				Configs: []*fn.Config{cfg},
				Irqs:    []*fn.Irq{explicitIRQ},
			},
			want: "config 'main.cfg' cannot share register 3 with 'main.irq.clear' because both are writable",
		},
		{
			name: "standalone IRQ clear",
			block: fn.Block{
				Configs: []*fn.Config{cfg},
				Irqs: []*fn.Irq{{
					Func:      fn.Func{Name: "irq"},
					Clear:     "Explicit",
					ClearAddr: &addr,
					Access:    types.MakeSingleOneRegAccess(2, 0, 1),
				}},
			},
			want: "accesses of 'main.cfg' and 'main.irq.clear' overlap at register 3, bits 0:7",
		},
		{
			name: "proc parameter",
			block: fn.Block{
				Configs: []*fn.Config{cfg},
				Procs:   []*fn.Proc{{Func: fn.Func{Name: "p"}, Params: []*fn.Param{param}, CallAddr: &addr}},
			},
			want: "config 'main.cfg' cannot share register 3 with 'main.p.arg' because both are writable",
		},
		{
			name: "delayed proc call on the return register",
			block: fn.Block{
				Configs: []*fn.Config{cfg},
				Procs: []*fn.Proc{{
					Func:     fn.Func{Name: "p"},
					Delay:    &types.Time{Ns: 10},
					Returns:  []*fn.Return{{Func: fn.Func{Name: "result"}, Access: high}},
					CallAddr: &addr,
					ExitAddr: &addr,
				}},
			},
			want: "config 'main.cfg' cannot share register 3 with 'main.p.call' because both are writable",
		},
		{
			name: "empty proc",
			block: fn.Block{
				Configs: []*fn.Config{cfg},
				Procs:   []*fn.Proc{{Func: fn.Func{Name: "p"}, CallAddr: &addr}},
			},
			want: "accesses of 'main.cfg' and 'main.p.call' overlap at register 3, bits 0:7",
		},
		{
			name: "stream parameter",
			block: fn.Block{
				Configs: []*fn.Config{cfg},
				Streams: []*fn.Stream{{Func: fn.Func{Name: "s"}, Params: []*fn.Param{param}, StbAddr: addr}},
			},
			want: "config 'main.cfg' cannot share register 3 with 'main.s.arg' because both are writable",
		},
		{
			name: "empty stream",
			block: fn.Block{
				Configs: []*fn.Config{cfg},
				Streams: []*fn.Stream{{Func: fn.Func{Name: "s"}, StbAddr: addr}},
			},
			want: "accesses of 'main.cfg' and 'main.s.strobe' overlap at register 3, bits 0:7",
		},
		{
			name: "grouped config",
			block: fn.Block{
				Configs: []*fn.Config{cfg},
				Groups:  []*fn.Group{{Func: fn.Func{Name: "g"}, Configs: []*fn.Config{other}}},
			},
			want: "config 'main.cfg' cannot share register 3 with 'main.g.other' because both are writable",
		},
		{
			name: "grouped mask",
			block: fn.Block{
				Configs: []*fn.Config{cfg},
				Groups:  []*fn.Group{{Func: fn.Func{Name: "g"}, Masks: []*fn.Mask{mask}}},
			},
			want: "config 'main.cfg' cannot share register 3 with 'main.g.mask' because both are writable",
		},
		{
			name: "grouped IRQ enable",
			block: fn.Block{
				Configs: []*fn.Config{cfg},
				Groups:  []*fn.Group{{Func: fn.Func{Name: "g"}, Irqs: []*fn.Irq{enabledIRQ}}},
			},
			want: "config 'main.cfg' cannot share register 3 with 'main.g.irq.enable' because both are writable",
		},
		{
			name: "grouped explicit IRQ clear",
			block: fn.Block{
				Configs: []*fn.Config{cfg},
				Groups:  []*fn.Group{{Func: fn.Func{Name: "g"}, Irqs: []*fn.Irq{explicitIRQ}}},
			},
			want: "config 'main.cfg' cannot share register 3 with 'main.g.irq.clear' because both are writable",
		},
		{
			name: "grouped parameter",
			block: fn.Block{
				Configs: []*fn.Config{cfg},
				Groups:  []*fn.Group{{Func: fn.Func{Name: "g"}, Params: []*fn.Param{param}}},
			},
			want: "config 'main.cfg' cannot share register 3 with 'main.g.arg' because both are writable",
		},
		{
			name: "config in the last register of a wide mask",
			block: fn.Block{
				Configs: []*fn.Config{other},
				Masks:   []*fn.Mask{{Func: fn.Func{Name: "wide"}, Access: types.MakeSingleNRegsAccess(2, 0, 40)}},
			},
			want: "config 'main.other' cannot share register 3 with 'main.wide' because both are writable",
		},
		{
			name: "mask in the middle register of a config array",
			block: fn.Block{
				Configs: []*fn.Config{{
					Func:   fn.Func{Name: "array", IsArray: true, Count: 3},
					Access: types.MakeArrayOneInRegAccess(3, 2, 0, 8),
				}},
				Masks: []*fn.Mask{mask},
			},
			want: "config 'main.array' cannot share register 3 with 'main.mask' because both are writable",
		},
		{
			name: "wide proc return with call in a different register",
			block: fn.Block{
				Configs: []*fn.Config{other},
				Procs: []*fn.Proc{{
					Func:     fn.Func{Name: "p"},
					Delay:    &types.Time{Ns: 10},
					CallAddr: &previousAddr,
					ExitAddr: &addr,
					Returns: []*fn.Return{{
						Func:   fn.Func{Name: "result"},
						Access: types.MakeSingleNRegsAccess(previousAddr, 0, 40),
					}},
				}},
			},
		},
		{
			name: "read-only status",
			block: fn.Block{
				Configs:  []*fn.Config{cfg},
				Statuses: []*fn.Status{{Func: fn.Func{Name: "status"}, Access: high}},
			},
		},
		{
			name: "mask in a separate register",
			block: fn.Block{
				Configs: []*fn.Config{cfg},
				Masks:   []*fn.Mask{{Func: fn.Func{Name: "mask"}, Access: types.MakeSingleOneRegAccess(4, 0, 8)}},
			},
		},
		{
			name: "config and mask in the same group",
			block: fn.Block{
				Groups: []*fn.Group{{Func: fn.Func{Name: "g"}, Configs: []*fn.Config{cfg}, Masks: []*fn.Mask{mask}}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.block.Name = "main"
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
