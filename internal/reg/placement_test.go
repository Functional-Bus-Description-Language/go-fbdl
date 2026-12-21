package reg

import (
	"testing"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/check"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/gap"
)

func TestNestedBlockAddresses(t *testing.T) {
	status := &fn.Status{Width: 32}
	channels := &fn.Block{
		Func:     fn.Func{Name: "channels", IsArray: true, Count: 2},
		Configs:  []*fn.Config{{Width: 32}},
		Statuses: []*fn.Status{status},
	}
	leaf := &fn.Block{
		Func:    fn.Func{Name: "leaf", Count: 1},
		Configs: []*fn.Config{{Width: 32}},
	}
	aux := &fn.Block{
		Func:      fn.Func{Name: "aux", Count: 1},
		Configs:   []*fn.Config{{Width: 32}},
		Subblocks: []*fn.Block{leaf},
	}
	modules := &fn.Block{
		Func:      fn.Func{Name: "modules", IsArray: true, Count: 3},
		Configs:   []*fn.Config{{Width: 32}},
		Subblocks: []*fn.Block{channels, aux},
	}
	bus := fn.Block{
		Func:      fn.Func{Name: "main", Count: 1},
		Width:     32,
		Subblocks: []*fn.Block{modules},
	}

	if err := Registerify(&bus, false); err != nil {
		t.Fatal(err)
	}
	if err := check.Bus(&bus); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		block *fn.Block
		want  types.SingleRange
	}{
		{&bus, types.SingleRange{Start: 0, End: 31}},
		{modules, types.SingleRange{Start: 8, End: 31}},
		{aux, types.SingleRange{Start: 2, End: 3}},
		{leaf, types.SingleRange{Start: 1, End: 1}},
		{channels, types.SingleRange{Start: 4, End: 7}},
	} {
		if got := test.block.AddrSpace; got != test.want {
			t.Errorf("%s address space = %s, want %s", test.block.Name, got, test.want)
		}
	}

	base := bus.InstanceBaseAddr(0, 0)
	for i, want := range [][2]int64{{13, 15}, {21, 23}, {29, 31}} {
		moduleBase := modules.InstanceBaseAddr(base, int64(i))
		auxBase := aux.InstanceBaseAddr(moduleBase, 0)
		if got, want := leaf.InstanceBaseAddr(auxBase, 0), moduleBase+3; got != want {
			t.Errorf("modules[%d].aux.leaf address = %d, want %d", i, got, want)
		}
		for j, addr := range want {
			channelBase := channels.InstanceBaseAddr(moduleBase, int64(j))
			if got := channelBase + status.Access.StartAddr; got != addr {
				t.Errorf("modules[%d].channels[%d] status address = %d, want %d", i, j, got, addr)
			}
		}
	}
}

func TestRegisterificationOrder(t *testing.T) {
	array := fn.Func{IsArray: true, Count: 2}
	bus := fn.Block{
		Width:   32,
		Procs:   []*fn.Proc{{}},
		Streams: []*fn.Stream{{}},
		Statics: []*fn.Static{{Width: 32}, {Func: array, Width: 32}},
		Configs: []*fn.Config{{Width: 32, Atomic: true}, {Func: array, Width: 16}},
		Masks: []*fn.Mask{
			{Width: 32},
			{Width: 8, Atomic: true},
			{Width: 16, Atomic: true},
			{Width: 16, Atomic: true},
			{Func: array, Width: 16},
		},
		Statuses: []*fn.Status{{Width: 32, Atomic: true}, {Func: array, Width: 16}},
		Irqs: []*fn.Irq{
			{OutTrigger: "Edge", AddEnable: true},
			{Func: array, OutTrigger: "Edge", AddEnable: true},
		},
	}

	if err := Registerify(&bus, false); err != nil {
		t.Fatal(err)
	}

	// Look up each field by declaration index. Placement must not reorder
	// the original slices. All fields here require fresh registers.
	if bus.Procs[0].CallAddr == nil || *bus.Procs[0].CallAddr != 1 {
		t.Fatal("expected procedure call at address 1")
	}
	tests := []struct {
		name      string
		got, want int64
	}{
		{"stream", bus.Streams[0].StbAddr, 2},
		{"static array", bus.Statics[1].Access.StartAddr, 3},
		{"config array", bus.Configs[1].Access.StartAddr, 5},
		{"mask array", bus.Masks[4].Access.StartAddr, 6},
		{"status array", bus.Statuses[1].Access.StartAddr, 7},
		{"static single", bus.Statics[0].Access.StartAddr, 8},
		{"config single", bus.Configs[0].Access.StartAddr, 9},
		{"first wide atomic mask", bus.Masks[2].Access.StartAddr, 10},
		{"second wide atomic mask", bus.Masks[3].Access.StartAddr, 11},
		{"narrow atomic mask", bus.Masks[1].Access.StartAddr, 12},
		{"non-atomic mask", bus.Masks[0].Access.StartAddr, 13},
		{"status single", bus.Statuses[0].Access.StartAddr, 14},
		{"IRQ array", bus.Irqs[1].EnableAccess.StartAddr, 15},
		{"IRQ single", bus.Irqs[0].EnableAccess.StartAddr, 16},
	}
	for _, test := range tests {
		if test.got != test.want {
			t.Errorf("%s address = %d, want %d", test.name, test.got, test.want)
		}
	}
}

func TestArrayGaps(t *testing.T) {
	busWidth = 32
	types.Init(busWidth)

	type span struct {
		first, last, startBit int64
	}
	tests := []struct {
		name string
		want types.Access
		gaps []span
	}{
		{"one register", types.MakeArrayOneRegAccess(3, 1, 0, 7), []span{{1, 1, 21}}},
		{"one per register", types.MakeArrayOneInRegAccess(3, 1, 0, 25), []span{{1, 3, 25}}},
		{"packed", types.MakeArrayNInRegAccess(6, 1, 15), []span{{1, 3, 30}}},
		{"packed with partial end", types.MakeArrayNInRegMInEndRegAccess(5, 1, 15), []span{{1, 2, 30}, {3, 3, 15}}},
		{"two unequal gaps", types.MakeArrayNInRegMInEndRegAccess(3, 1, 15), []span{{1, 1, 30}, {2, 2, 15}}},
		{"only final gap", types.MakeArrayNInRegMInEndRegAccess(5, 1, 8), []span{{2, 2, 8}}},
		{"wide items", types.MakeArrayOneInNRegsAccess(3, 1, 40), []span{{2, 2, 8}, {4, 4, 8}, {6, 6, 8}}},
		{"exact fit", types.MakeArrayNInRegAccess(8, 1, 8), nil},
		{"wide exact fit", types.MakeArrayOneInNRegsAccess(2, 1, 64), nil},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkGaps := func(pool *gap.Pool, gapType gap.Type) {
				t.Helper()
				for _, g := range test.gaps {
					if g.first == g.last {
						want := gap.Single{Addr: g.first, StartBit: g.startBit, EndBit: 31, Type: gapType}
						if got, ok := pool.GetSingle(1, gapType); !ok || got != want {
							t.Errorf("single gap = %+v, want %+v", got, want)
						}
					} else {
						want := gap.Array{StartAddr: g.first, EndAddr: g.last, StartBit: g.startBit, EndBit: 31, Type: gapType}
						if got, ok := pool.GetArray(g.last-g.first+1, 1, gapType); !ok || got != want {
							t.Errorf("array gap = %+v, want %+v", got, want)
						}
					}
				}
				if g, ok := pool.GetSingle(1, gap.ReadOnly); ok {
					t.Errorf("unexpected gap %+v", g)
				}
			}

			array := fn.Func{IsArray: true, Count: test.want.ItemCount}
			var statusPool gap.Pool
			st := &fn.Status{Func: array, Width: test.want.ItemWidth}
			next := regStatusArray(st, 1, &statusPool)
			if st.Access != test.want || next != test.want.EndAddr+1 {
				t.Fatalf("status access = %+v, next = %d, want %+v, next = %d", st.Access, next, test.want, test.want.EndAddr+1)
			}
			checkGaps(&statusPool, gap.ReadWrite)

			var configPool gap.Pool
			cfg := &fn.Config{Func: array, Width: test.want.ItemWidth}
			next = regConfig(cfg, 1, &configPool)
			if cfg.Access != test.want || next != test.want.EndAddr+1 {
				t.Fatalf("config access = %+v, next = %d, want %+v, next = %d", cfg.Access, next, test.want, test.want.EndAddr+1)
			}
			checkGaps(&configPool, gap.ReadOnly)

			var maskPool gap.Pool
			mask := &fn.Mask{Func: array, Width: test.want.ItemWidth}
			next = regMask(mask, 1, &maskPool)
			if mask.Access != test.want || next != test.want.EndAddr+1 {
				t.Fatalf("mask access = %+v, next = %d, want %+v, next = %d", mask.Access, next, test.want, test.want.EndAddr+1)
			}
			checkGaps(&maskPool, gap.ReadOnly)
		})
	}
}

func TestMaskPlacement(t *testing.T) {
	// Register 1 has a write-only gap. Register 2 has a read-write gap.
	// The config needs a fresh register and leaves a read-only gap.
	bus := fn.Block{
		Width: 32,
		Statics: []*fn.Static{
			{Width: 20, ReadValue: `x"00000"`},
			{Width: 16},
		},
		Configs: []*fn.Config{{Width: 20}},
		Masks: []*fn.Mask{
			{Width: 12, Atomic: true},
			{Width: 4, Atomic: false},
		},
		Statuses: []*fn.Status{{Width: 4}},
		Irqs:     []*fn.Irq{{OutTrigger: "Level", Clear: "Explicit"}},
	}

	if err := Registerify(&bus, false); err != nil {
		t.Fatal(err)
	}
	if err := check.Bus(&bus); err != nil {
		t.Fatal(err)
	}

	// Only the status can use the four bits left above the first mask.
	tests := []struct {
		name      string
		got, want types.Access
	}{
		{"config", bus.Configs[0].Access, types.MakeSingleAccess(3, 0, 20)},
		{"mask in static gap", bus.Masks[0].Access, types.MakeSingleAccess(2, 16, 12)},
		{"independent mask", bus.Masks[1].Access, types.MakeSingleAccess(4, 0, 4)},
		{"status in mask gap", bus.Statuses[0].Access, types.MakeSingleAccess(2, 28, 4)},
		{"explicit IRQ clear", bus.Irqs[0].Access, types.MakeSingleAccess(5, 0, 1)},
	}
	for _, test := range tests {
		if test.got != test.want {
			t.Errorf("%s = %+v, want %+v", test.name, test.got, test.want)
		}
	}
}
