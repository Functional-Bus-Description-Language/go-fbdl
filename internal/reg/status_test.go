package reg

import (
	"testing"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/check"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/gap"
)

func TestStatusGaps(t *testing.T) {
	wide := &fn.Status{Width: 24, Atomic: true}
	narrow := &fn.Status{Width: 4}
	irq := &fn.Irq{OutTrigger: "Level", Clear: "Explicit"}
	bus := fn.Block{
		Width:    32,
		Configs:  []*fn.Config{{Width: 8}},
		Statics:  []*fn.Static{{Width: 16}},
		Statuses: []*fn.Status{wide, narrow},
		Irqs:     []*fn.Irq{irq},
	}

	if err := Registerify(&bus, false); err != nil {
		t.Fatal(err)
	}
	if err := check.Bus(&bus); err != nil {
		t.Fatal(err)
	}

	// The static and config leave eight read-only bits for the narrow status.
	if want := types.MakeSingleAccess(1, 24, 4); narrow.Access != want {
		t.Errorf("narrow status = %+v, want %+v", narrow.Access, want)
	}
	if want := types.MakeSingleAccess(2, 0, 24); wide.Access != want {
		t.Errorf("wide status = %+v, want %+v", wide.Access, want)
	}
	// The IRQ needs a writable gap, so it must share with the wide status.
	if want := types.MakeSingleAccess(2, 24, 1); irq.Access != want {
		t.Errorf("IRQ = %+v, want %+v", irq.Access, want)
	}
}

func TestStatusSingleNRegsGaps(t *testing.T) {
	busWidth = 32
	types.Init(busWidth)

	tests := []struct {
		name  string
		width int64
		want  types.Access
	}{
		{"exact fit", 40, types.MakeSingleAccess(2, 24, 40)},
		{"partial last register", 67, types.MakeSingleAccess(2, 24, 67)},
		{"would need another register", 41, types.MakeSingleAccess(3, 0, 41)},
		{"multiple of bus width", 64, types.MakeSingleAccess(3, 0, 64)},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var pool gap.Pool
			earlier := gap.Single{Addr: 1, StartBit: 16, EndBit: 31, Type: gap.ReadWrite}
			last := gap.Single{Addr: 2, StartBit: 24, EndBit: 31, Type: gap.ReadOnly}
			pool.Add(earlier)
			pool.Add(last)
			st := &fn.Status{Width: test.width}
			next := regStatus(st, 3, &pool)
			if st.Access != test.want || next != test.want.EndAddr+1 {
				t.Fatalf("access = %+v, next = %d, want %+v, next = %d", st.Access, next, test.want, test.want.EndAddr+1)
			}
			if got, ok := pool.GetSingle(16, gap.ReadWrite); !ok || got != earlier {
				t.Errorf("earlier gap = %+v, want %+v", got, earlier)
			}
			if test.want.StartAddr == 3 {
				if got, ok := pool.GetSingle(8, gap.ReadOnly); !ok || got != last {
					t.Errorf("unused gap = %+v, want %+v", got, last)
				}
			}
			if test.want.EndBit < 31 {
				want := gap.Single{Addr: next - 1, StartBit: test.want.EndBit + 1, EndBit: 31, Type: gap.ReadWrite}
				if got, ok := pool.GetSingle(1, gap.ReadWrite); !ok || got != want {
					t.Errorf("new gap = %+v, want %+v", got, want)
				}
			}
			if g, ok := pool.GetSingle(1, gap.ReadOnly); ok {
				t.Errorf("unexpected gap %+v", g)
			}
		})
	}
}

func TestStatusArrayReuse(t *testing.T) {
	large := &fn.Status{Func: fn.Func{IsArray: true, Count: 5}, Width: 20, Atomic: true}
	small := &fn.Status{Func: fn.Func{IsArray: true, Count: 3}, Width: 8}
	rest := &fn.Status{Func: fn.Func{IsArray: true, Count: 3}, Width: 4}
	tail := &fn.Status{Func: fn.Func{IsArray: true, Count: 2}, Width: 12}
	bus := fn.Block{Width: 32, Statuses: []*fn.Status{large, small, rest, tail}}
	if err := Registerify(&bus, false); err != nil {
		t.Fatal(err)
	}

	if err := check.Bus(&bus); err != nil {
		t.Fatal(err)
	}
	if bus.Sizes.Own != 6 {
		t.Errorf("bus uses %d registers including ID, want 6", bus.Sizes.Own)
	}
	if want := types.MakeArrayOneInRegAccess(2, 1, 20, 12); tail.Access != want {
		t.Errorf("tail = %+v, want %+v", tail.Access, want)
	}
	if want := types.MakeArrayOneInRegAccess(3, 3, 20, 8); small.Access != want {
		t.Errorf("small = %+v, want %+v", small.Access, want)
	}
	if want := types.MakeArrayOneInRegAccess(3, 3, 28, 4); rest.Access != want {
		t.Errorf("rest = %+v, want %+v", rest.Access, want)
	}
}

func TestStatusArrayGaps(t *testing.T) {
	busWidth = 32
	types.Init(busWidth)

	var pool gap.Pool
	write := gap.Single{Addr: 1, StartBit: 16, EndBit: 31, Type: gap.WriteOnly}
	pool.Add(write)
	pool.Add(gap.Single{Addr: 2, StartBit: 8, EndBit: 31, Type: gap.ReadOnly})
	st := &fn.Status{Func: fn.Func{IsArray: true, Count: 2}, Width: 8}

	next := regStatus(st, 3, &pool)
	if want := types.MakeArrayOneRegAccess(2, 2, 8, 8); st.Access != want || next != 3 {
		t.Fatalf("access = %+v, next = %d, want %+v, next = 3", st.Access, next, want)
	}
	read := gap.Single{Addr: 2, StartBit: 24, EndBit: 31, Type: gap.ReadOnly}
	if got, ok := pool.GetSingle(8, gap.ReadOnly); !ok || got != read {
		t.Errorf("readable gap = %+v, want %+v", got, read)
	}
	if got, ok := pool.GetSingle(8, gap.WriteOnly); !ok || got != write {
		t.Errorf("writable gap = %+v, want %+v", got, write)
	}
}
