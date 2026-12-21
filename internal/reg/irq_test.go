package reg

import (
	"testing"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"
)

func TestOutEdgeIRQ(t *testing.T) {
	edge := &fn.Irq{OutTrigger: "Edge", Clear: "Explicit"}
	enabled := &fn.Irq{OutTrigger: "Edge", Clear: "Explicit", AddEnable: true}
	array := &fn.Irq{
		Func:       fn.Func{IsArray: true, Count: 33},
		OutTrigger: "Edge",
		AddEnable:  true,
	}
	level := &fn.Irq{OutTrigger: "Level", Clear: "Explicit"}
	bus := fn.Block{
		Width:    32,
		Statuses: []*fn.Status{{Width: 31}},
		Irqs:     []*fn.Irq{edge, enabled, array, level},
	}

	if err := Registerify(&bus, false); err != nil {
		t.Fatal(err)
	}

	for i, irq := range bus.Irqs[:3] {
		if irq.Access != (types.Access{}) || irq.ClearAddr != nil {
			t.Errorf("edge irq %d has status or clear access: %+v", i, irq)
		}
	}
	if edge.EnableAccess != (types.Access{}) {
		t.Errorf("unexpected enable access: %+v", edge.EnableAccess)
	}
	if want := types.MakeSingleAccess(4, 0, 1); enabled.EnableAccess != want {
		t.Errorf("enable access = %+v, want %+v", enabled.EnableAccess, want)
	}
	if want := types.MakeArrayNRegsAccess(33, 2, 0, 1); array.EnableAccess != want {
		t.Errorf("array enable access = %+v, want %+v", array.EnableAccess, want)
	}
	if want := types.MakeSingleAccess(1, 31, 1); level.Access != want {
		t.Errorf("level irq access = %+v, want %+v", level.Access, want)
	}
	if bus.Sizes.Own != 5 {
		t.Errorf("bus uses %d registers, want 5", bus.Sizes.Own)
	}
}

func TestEnabledLevelIRQ(t *testing.T) {
	explicit := &fn.Irq{OutTrigger: "Level", Clear: "Explicit", AddEnable: true}
	onRead := &fn.Irq{OutTrigger: "Level", Clear: "On Read", AddEnable: true}
	next := &fn.Irq{OutTrigger: "Level", Clear: "On Read"}
	bus := fn.Block{Width: 32, Irqs: []*fn.Irq{explicit, onRead, next}}

	if err := Registerify(&bus, false); err != nil {
		t.Fatal(err)
	}

	if explicit.Access != types.MakeSingleAccess(1, 0, 1) ||
		explicit.EnableAccess != types.MakeSingleAccess(1, 1, 1) ||
		explicit.ClearAddr == nil || *explicit.ClearAddr != 2 {
		t.Errorf("unexpected explicitly cleared IRQ layout: %+v", explicit)
	}
	if onRead.Access != types.MakeSingleAccess(3, 0, 1) || onRead.ClearAddr != nil {
		t.Errorf("unexpected clear-on-read IRQ layout: %+v", onRead)
	}
	if want := types.MakeSingleAccess(4, 0, 1); onRead.EnableAccess != want {
		t.Errorf("clear-on-read enable access = %+v, want %+v", onRead.EnableAccess, want)
	}
	if next.Access.StartAddr != 5 || bus.Sizes.Own != 6 {
		t.Errorf("next IRQ address = %d, bus size = %d, want 5 and 6", next.Access.StartAddr, bus.Sizes.Own)
	}
}
