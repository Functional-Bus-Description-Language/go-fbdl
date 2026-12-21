package reg

import (
	"testing"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/check"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/gap"
)

func TestConfigAndMaskGaps(t *testing.T) {
	busWidth = 32
	types.Init(busWidth)

	tests := []struct {
		name         string
		width, count int64
		want         types.Access
		next         int64
		remaining    []gap.Single
	}{
		{"single", 8, 0, types.MakeSingleAccess(1, 16, 8), 2,
			[]gap.Single{{Addr: 1, StartBit: 24, EndBit: 31, Type: gap.ReadOnly}}},
		{"single exact fit", 16, 0, types.MakeSingleAccess(1, 16, 16), 2, nil},
		{"wide single", 40, 0, types.MakeSingleAccess(1, 16, 40), 3,
			[]gap.Single{{Addr: 2, StartBit: 24, EndBit: 31, Type: gap.ReadOnly}}},
		{"would span an extra register", 49, 0, types.MakeSingleAccess(2, 0, 49), 4,
			[]gap.Single{
				{Addr: 3, StartBit: 17, EndBit: 31, Type: gap.ReadOnly},
				{Addr: 1, StartBit: 16, EndBit: 31, Type: gap.ReadWrite},
			}},
		{"array in one register", 4, 3, types.MakeArrayOneRegAccess(3, 1, 16, 4), 2,
			[]gap.Single{{Addr: 1, StartBit: 28, EndBit: 31, Type: gap.ReadOnly}}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkGaps := func(pool *gap.Pool) {
				t.Helper()
				for _, want := range test.remaining {
					if got, ok := pool.GetSingle(1, gap.ReadOnly); !ok || got != want {
						t.Errorf("remaining gap = %+v, want %+v", got, want)
					}
				}
				if got, ok := pool.GetSingle(1, gap.ReadOnly); ok {
					t.Errorf("unexpected gap %+v", got)
				}
			}

			existing := gap.Single{Addr: 1, StartBit: 16, EndBit: 31, Type: gap.ReadWrite}
			field := fn.Func{IsArray: test.count > 0, Count: test.count}

			var configPool gap.Pool
			configPool.Add(existing)
			cfg := &fn.Config{Func: field, Width: test.width}
			next := regConfig(cfg, 2, &configPool)
			if cfg.Access != test.want || next != test.next {
				t.Fatalf("config access = %+v, next = %d, want %+v, next = %d", cfg.Access, next, test.want, test.next)
			}
			checkGaps(&configPool)

			var maskPool gap.Pool
			maskPool.Add(existing)
			mask := &fn.Mask{Func: field, Width: test.width}
			next = regMask(mask, 2, &maskPool)
			if mask.Access != test.want || next != test.next {
				t.Fatalf("mask access = %+v, next = %d, want %+v, next = %d", mask.Access, next, test.want, test.next)
			}
			checkGaps(&maskPool)
		})
	}

	for _, restricted := range []gap.Type{gap.ReadOnly, gap.WriteOnly} {
		var pool gap.Pool
		existing := gap.Single{Addr: 1, StartBit: 16, EndBit: 31, Type: restricted}
		pool.Add(existing)
		cfg := &fn.Config{Width: 8, Atomic: true}
		next := regConfig(cfg, 2, &pool)
		if want := types.MakeSingleAccess(2, 0, 8); cfg.Access != want || next != 3 {
			t.Errorf("config used restricted gap %+v, access = %+v", existing, cfg.Access)
		}
		if got, ok := pool.GetSingle(16, restricted); !ok || got != existing {
			t.Errorf("restricted gap = %+v, want %+v", got, existing)
		}
	}
}

func TestConfigAndMaskArrayReuse(t *testing.T) {
	busWidth = 32
	types.Init(busWidth)

	existing := gap.Array{StartAddr: 1, EndAddr: 5, StartBit: 20, EndBit: 31, Type: gap.ReadWrite}
	array := fn.Func{IsArray: true, Count: 3}
	want := types.MakeArrayOneInRegAccess(3, 1, 20, 8)

	// Only the registers touched by the array lose write access.
	checkGaps := func(pool *gap.Pool) {
		t.Helper()
		high := gap.Array{StartAddr: 1, EndAddr: 3, StartBit: 28, EndBit: 31, Type: gap.ReadOnly}
		tail := gap.Array{StartAddr: 4, EndAddr: 5, StartBit: 20, EndBit: 31, Type: gap.ReadWrite}
		if got, ok := pool.GetArray(3, 4, gap.ReadOnly); !ok || got != high {
			t.Errorf("high bits = %+v, want %+v", got, high)
		}
		if got, ok := pool.GetArray(2, 12, gap.ReadWrite); !ok || got != tail {
			t.Errorf("unused registers = %+v, want %+v", got, tail)
		}
	}

	var configPool gap.Pool
	configPool.Add(existing)
	cfg := &fn.Config{Func: array, Width: 8, Atomic: true}
	next := regConfig(cfg, 6, &configPool)
	if cfg.Access != want || next != 6 {
		t.Fatalf("config access = %+v, next = %d, want %+v, next = 6", cfg.Access, next, want)
	}
	checkGaps(&configPool)

	var maskPool gap.Pool
	maskPool.Add(existing)
	mask := &fn.Mask{Func: array, Width: 8, Atomic: true}
	next = regMask(mask, 6, &maskPool)
	if mask.Access != want || next != 6 {
		t.Fatalf("mask access = %+v, next = %d, want %+v, next = 6", mask.Access, next, want)
	}
	checkGaps(&maskPool)
}

func TestConfigAndMaskReadValue(t *testing.T) {
	busWidth = 32
	types.Init(busWidth)

	tests := []types.Access{
		types.MakeSingleAccess(4, 0, 8),
		types.MakeSingleAccess(4, 0, 40),
		types.MakeArrayOneRegAccess(3, 4, 0, 8),
		types.MakeArrayOneInRegAccess(3, 4, 0, 20),
		types.MakeArrayNInRegAccess(6, 4, 15),
		types.MakeArrayNInRegMInEndRegAccess(5, 4, 15),
		types.MakeArrayOneInNRegsAccess(3, 4, 40),
	}
	existing := gap.Array{StartAddr: 1, EndAddr: 3, StartBit: 8, EndBit: 31, Type: gap.ReadWrite}
	checkGaps := func(t *testing.T, pool *gap.Pool) {
		t.Helper()
		if got, ok := pool.GetArray(3, 24, gap.ReadWrite); !ok || got != existing {
			t.Errorf("original gap = %+v, want %+v", got, existing)
		}
		for _, required := range []gap.Type{gap.ReadOnly, gap.WriteOnly} {
			if got, ok := pool.GetSingle(1, required); ok {
				t.Errorf("unexpected gap next to field with read-value: %+v", got)
			}
		}
	}

	for _, want := range tests {
		field := fn.Func{IsArray: want.ItemCount > 1, Count: want.ItemCount}

		t.Run("config/"+want.Type, func(t *testing.T) {
			var pool gap.Pool
			pool.Add(existing)
			cfg := &fn.Config{Func: field, Width: want.ItemWidth, ReadValue: `x"00"`}
			next := regConfig(cfg, 4, &pool)
			if cfg.Access != want || next != want.EndAddr+1 {
				t.Fatalf("access = %+v, next = %d, want %+v, next = %d", cfg.Access, next, want, want.EndAddr+1)
			}
			checkGaps(t, &pool)
		})

		t.Run("mask/"+want.Type, func(t *testing.T) {
			var pool gap.Pool
			pool.Add(existing)
			mask := &fn.Mask{Func: field, Width: want.ItemWidth, ReadValue: `x"00"`}
			next := regMask(mask, 4, &pool)
			if mask.Access != want || next != want.EndAddr+1 {
				t.Fatalf("access = %+v, next = %d, want %+v, next = %d", mask.Access, next, want, want.EndAddr+1)
			}
			checkGaps(t, &pool)
		})
	}
}

func TestConfigPlacement(t *testing.T) {
	// Config arrays precede status arrays even when reversing their order
	// would save a register. Adding an IRQ must not change that decision.
	for _, withIRQ := range []bool{false, true} {
		array := fn.Func{IsArray: true, Count: 4}
		st := &fn.Status{Func: array, Width: 20, Atomic: true}
		cfg := &fn.Config{Func: array, Width: 8}
		bus := fn.Block{Width: 32, Statuses: []*fn.Status{st}, Configs: []*fn.Config{cfg}}
		if withIRQ {
			bus.Irqs = []*fn.Irq{{OutTrigger: "Level", Clear: "Explicit"}}
		}

		if err := Registerify(&bus, false); err != nil {
			t.Fatal(err)
		}
		if err := check.Bus(&bus); err != nil {
			t.Fatal(err)
		}
		if want := types.MakeArrayOneRegAccess(4, 1, 0, 8); cfg.Access != want {
			t.Errorf("config = %+v, want %+v", cfg.Access, want)
		}
		if want := types.MakeArrayOneInRegAccess(4, 2, 0, 20); st.Access != want {
			t.Errorf("status = %+v, want %+v", st.Access, want)
		}
		if bus.Sizes.Own != 6 {
			t.Errorf("bus uses %d registers including ID, want 6", bus.Sizes.Own)
		}
	}

	// A single config can use a gap left by a status array unless it needs
	// its own register to protect the first read.
	for _, test := range []struct {
		readValue types.BitStr
		addr, bit int64
	}{
		{"", 1, 20},
		{`x"00"`, 5, 0},
	} {
		st := &fn.Status{Func: fn.Func{IsArray: true, Count: 4}, Width: 20}
		cfg := &fn.Config{Width: 8, Atomic: true, ReadValue: test.readValue}
		bus := fn.Block{Width: 32, Statuses: []*fn.Status{st}, Configs: []*fn.Config{cfg}}
		if err := Registerify(&bus, false); err != nil {
			t.Fatal(err)
		}
		if want := types.MakeSingleAccess(test.addr, test.bit, 8); cfg.Access != want {
			t.Errorf("config with read-value %q = %+v, want %+v", test.readValue, cfg.Access, want)
		}
	}
}
