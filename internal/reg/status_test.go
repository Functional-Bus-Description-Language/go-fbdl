package reg

import (
	"testing"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/check"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/gap"
)

func TestStatusGaps(t *testing.T) {
	once := &fn.Status{Width: 24, Atomic: true, ReadValue: `x"000000"`}
	regular := &fn.Status{Width: 8}
	irq := &fn.Irq{OutTrigger: "Level", Clear: "Explicit"}
	bus := fn.Block{
		Width:    32,
		Configs:  []*fn.Config{{Width: 8}},
		Statics:  []*fn.Static{{Width: 24, ReadValue: `x"000000"`}},
		Statuses: []*fn.Status{once, regular},
		Irqs:     []*fn.Irq{irq},
	}

	Registerify(&bus, false)

	// Reading the config would consume the first read of the 24-bit status.
	if want := types.MakeSingleAccess(3, 0, 24); once.Access != want {
		t.Errorf("status with read-value = %+v, want %+v", once.Access, want)
	}
	// Both eight-bit gaps are WriteOnly, so the regular status uses the config gap.
	if want := types.MakeSingleAccess(1, 8, 8); regular.Access != want {
		t.Errorf("regular status = %+v, want %+v", regular.Access, want)
	}
	// The remaining config gap is still ReadOnly, so the IRQ needs a new register.
	if want := types.MakeSingleAccess(4, 0, 1); irq.Access != want {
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
			next := regStatusSingle(st, 3, &pool)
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

func TestStatusArrayGaps(t *testing.T) {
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
			var pool gap.Pool
			st := &fn.Status{Func: fn.Func{IsArray: true, Count: test.want.ItemCount}, Width: test.want.ItemWidth}
			next := regStatusArray(st, 1, &pool)
			if st.Access != test.want || next != test.want.EndAddr+1 {
				t.Fatalf("access = %+v, next = %d, want %+v, next = %d", st.Access, next, test.want, test.want.EndAddr+1)
			}
			for _, g := range test.gaps {
				if g.first == g.last {
					want := gap.Single{Addr: g.first, StartBit: g.startBit, EndBit: 31, Type: gap.ReadWrite}
					if got, ok := pool.GetSingle(1, gap.ReadWrite); !ok || got != want {
						t.Errorf("single gap = %+v, want %+v", got, want)
					}
				} else {
					want := gap.Array{StartAddr: g.first, EndAddr: g.last, StartBit: g.startBit, EndBit: 31, Type: gap.ReadWrite}
					if got, ok := pool.GetArray(g.last-g.first+1, 1, gap.ReadWrite); !ok || got != want {
						t.Errorf("array gap = %+v, want %+v", got, want)
					}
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
	Registerify(&bus, false)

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

func TestStatusArrayReadValue(t *testing.T) {
	busWidth = 32
	types.Init(busWidth)

	var pool gap.Pool
	pool.Add(gap.Single{Addr: 1, StartBit: 8, EndBit: 31, Type: gap.ReadOnly})
	once := &fn.Status{Func: fn.Func{IsArray: true, Count: 3}, Width: 8, ReadValue: `x"00"`}
	regular := &fn.Status{Func: fn.Func{IsArray: true, Count: 2}, Width: 8}

	next := regAtomicStatus(once, 2, &pool)
	if want := types.MakeArrayOneRegAccess(3, 2, 0, 8); once.Access != want || next != 3 {
		t.Fatalf("read-value access = %+v, next = %d, want %+v, next = 3", once.Access, next, want)
	}
	next = regNonAtomicStatus(regular, next, &pool)
	if want := types.MakeArrayOneRegAccess(2, 1, 8, 8); regular.Access != want || next != 3 {
		t.Fatalf("regular access = %+v, next = %d, want %+v, next = 3", regular.Access, next, want)
	}
	read := gap.Single{Addr: 1, StartBit: 24, EndBit: 31, Type: gap.ReadOnly}
	write := gap.Single{Addr: 2, StartBit: 24, EndBit: 31, Type: gap.WriteOnly}
	if got, ok := pool.GetSingle(8, gap.ReadOnly); !ok || got != read {
		t.Errorf("readable gap = %+v, want %+v", got, read)
	}
	if got, ok := pool.GetSingle(8, gap.WriteOnly); !ok || got != write {
		t.Errorf("writable gap = %+v, want %+v", got, write)
	}
}
