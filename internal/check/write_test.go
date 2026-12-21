package check

import (
	"testing"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"
)

func TestStandaloneConfigAndMaskRegisterSharing(t *testing.T) {
	types.Init(32)

	// Use disjoint bits so only sharing the register can cause a collision.
	previousAddr := int64(2)
	addr := int64(3)
	low := types.MakeSingleOneRegAccess(addr, 0, 8)
	high := types.MakeSingleOneRegAccess(addr, 8, 8)
	irqBit := types.MakeSingleOneRegAccess(addr, 8, 1)

	cfg := &fn.Config{Func: fn.Func{Name: "cfg"}, Access: low}
	other := &fn.Config{Func: fn.Func{Name: "other"}, Access: high}
	lowMask := &fn.Mask{Func: fn.Func{Name: "flags"}, Access: low}
	highMask := &fn.Mask{Func: fn.Func{Name: "mask"}, Access: high}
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
		// Standalone configs.
		{
			name:  "another config",
			block: fn.Block{Configs: []*fn.Config{cfg, other}},
			want:  "config 'main.cfg' cannot share register 3 with 'main.other' because both are writable",
		},
		{
			name: "config and mask",
			block: fn.Block{
				Configs: []*fn.Config{cfg},
				Masks:   []*fn.Mask{highMask},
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
				Groups:  []*fn.Group{{Func: fn.Func{Name: "g"}, Masks: []*fn.Mask{highMask}}},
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
				Masks: []*fn.Mask{highMask},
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
				Groups: []*fn.Group{{Func: fn.Func{Name: "g"}, Configs: []*fn.Config{cfg}, Masks: []*fn.Mask{highMask}}},
			},
		},

		// Standalone masks.
		{
			name:  "two masks",
			block: fn.Block{Masks: []*fn.Mask{lowMask, highMask}},
			want:  "mask 'main.flags' cannot share register 3 with 'main.mask' because both are writable",
		},
		{
			name: "mask and IRQ enable",
			block: fn.Block{
				Masks: []*fn.Mask{lowMask},
				Irqs:  []*fn.Irq{enabledIRQ},
			},
			want: "mask 'main.flags' cannot share register 3 with 'main.irq.enable' because both are writable",
		},
		{
			name: "mask and explicit IRQ clear on the flag register",
			block: fn.Block{
				Masks: []*fn.Mask{lowMask},
				Irqs:  []*fn.Irq{explicitIRQ},
			},
			want: "mask 'main.flags' cannot share register 3 with 'main.irq.clear' because both are writable",
		},
		{
			name: "mask and standalone IRQ clear",
			block: fn.Block{
				Masks: []*fn.Mask{lowMask},
				Irqs: []*fn.Irq{{
					Func:      fn.Func{Name: "irq"},
					Clear:     "Explicit",
					ClearAddr: &addr,
					Access:    types.MakeSingleOneRegAccess(2, 0, 1),
				}},
			},
			want: "accesses of 'main.irq.clear' and 'main.flags' overlap at register 3, bits 0:7",
		},
		{
			name: "mask and proc parameter",
			block: fn.Block{
				Masks: []*fn.Mask{lowMask},
				Procs: []*fn.Proc{{Func: fn.Func{Name: "p"}, Params: []*fn.Param{param}, CallAddr: &addr}},
			},
			want: "mask 'main.flags' cannot share register 3 with 'main.p.arg' because both are writable",
		},
		{
			name: "mask and delayed proc call on the return register",
			block: fn.Block{
				Masks: []*fn.Mask{lowMask},
				Procs: []*fn.Proc{{
					Func:     fn.Func{Name: "p"},
					Delay:    &types.Time{Ns: 10},
					Returns:  []*fn.Return{{Func: fn.Func{Name: "result"}, Access: high}},
					CallAddr: &addr,
					ExitAddr: &addr,
				}},
			},
			want: "mask 'main.flags' cannot share register 3 with 'main.p.call' because both are writable",
		},
		{
			name: "mask and empty proc",
			block: fn.Block{
				Masks: []*fn.Mask{lowMask},
				Procs: []*fn.Proc{{Func: fn.Func{Name: "p"}, CallAddr: &addr}},
			},
			want: "accesses of 'main.flags' and 'main.p.call' overlap at register 3, bits 0:7",
		},
		{
			name: "mask and stream parameter",
			block: fn.Block{
				Masks:   []*fn.Mask{lowMask},
				Streams: []*fn.Stream{{Func: fn.Func{Name: "s"}, Params: []*fn.Param{param}, StbAddr: addr}},
			},
			want: "mask 'main.flags' cannot share register 3 with 'main.s.arg' because both are writable",
		},
		{
			name: "mask and empty stream",
			block: fn.Block{
				Masks:   []*fn.Mask{lowMask},
				Streams: []*fn.Stream{{Func: fn.Func{Name: "s"}, StbAddr: addr}},
			},
			want: "accesses of 'main.flags' and 'main.s.strobe' overlap at register 3, bits 0:7",
		},
		{
			name: "mask and grouped config",
			block: fn.Block{
				Masks:  []*fn.Mask{lowMask},
				Groups: []*fn.Group{{Func: fn.Func{Name: "g"}, Configs: []*fn.Config{other}}},
			},
			want: "mask 'main.flags' cannot share register 3 with 'main.g.other' because both are writable",
		},
		{
			name: "mask and grouped mask",
			block: fn.Block{
				Masks:  []*fn.Mask{lowMask},
				Groups: []*fn.Group{{Func: fn.Func{Name: "g"}, Masks: []*fn.Mask{highMask}}},
			},
			want: "mask 'main.flags' cannot share register 3 with 'main.g.mask' because both are writable",
		},
		{
			name: "mask and grouped IRQ enable",
			block: fn.Block{
				Masks:  []*fn.Mask{lowMask},
				Groups: []*fn.Group{{Func: fn.Func{Name: "g"}, Irqs: []*fn.Irq{enabledIRQ}}},
			},
			want: "mask 'main.flags' cannot share register 3 with 'main.g.irq.enable' because both are writable",
		},
		{
			name: "mask and grouped explicit IRQ clear",
			block: fn.Block{
				Masks:  []*fn.Mask{lowMask},
				Groups: []*fn.Group{{Func: fn.Func{Name: "g"}, Irqs: []*fn.Irq{explicitIRQ}}},
			},
			want: "mask 'main.flags' cannot share register 3 with 'main.g.irq.clear' because both are writable",
		},
		{
			name: "mask and grouped parameter",
			block: fn.Block{
				Masks:  []*fn.Mask{lowMask},
				Groups: []*fn.Group{{Func: fn.Func{Name: "g"}, Params: []*fn.Param{param}}},
			},
			want: "mask 'main.flags' cannot share register 3 with 'main.g.arg' because both are writable",
		},
		{
			name: "stream parameter in the last register of a wide mask",
			block: fn.Block{
				Masks:   []*fn.Mask{{Func: fn.Func{Name: "wide"}, Access: types.MakeSingleNRegsAccess(2, 0, 40)}},
				Streams: []*fn.Stream{{Func: fn.Func{Name: "s"}, Params: []*fn.Param{param}, StbAddr: addr}},
			},
			want: "mask 'main.wide' cannot share register 3 with 'main.s.arg' because both are writable",
		},
		{
			name: "proc parameter in the middle register of a mask array",
			block: fn.Block{
				Masks: []*fn.Mask{{
					Func:   fn.Func{Name: "array", IsArray: true, Count: 3},
					Access: types.MakeArrayOneInRegAccess(3, 2, 0, 8),
				}},
				Procs: []*fn.Proc{{Func: fn.Func{Name: "p"}, Params: []*fn.Param{param}, CallAddr: &addr}},
			},
			want: "mask 'main.array' cannot share register 3 with 'main.p.arg' because both are writable",
		},
		{
			name: "mask and read-only status",
			block: fn.Block{
				Masks:    []*fn.Mask{lowMask},
				Statuses: []*fn.Status{{Func: fn.Func{Name: "status"}, Access: high}},
			},
		},
		{
			name: "masks in separate registers",
			block: fn.Block{
				Masks: []*fn.Mask{lowMask, {Func: fn.Func{Name: "next"}, Access: types.MakeSingleOneRegAccess(4, 0, 8)}},
			},
		},
		{
			name: "two masks in the same group",
			block: fn.Block{
				Groups: []*fn.Group{{Func: fn.Func{Name: "g"}, Masks: []*fn.Mask{lowMask, highMask}}},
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
