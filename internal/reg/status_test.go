package reg

import (
	"testing"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"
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
