package check

import (
	"testing"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"
)

func TestOutEdgeIRQAccess(t *testing.T) {
	types.Init(32)

	level := &fn.Irq{
		Func:       fn.Func{Name: "level"},
		OutTrigger: "Level",
		Access:     types.MakeSingleOneRegAccess(0, 0, 1),
	}
	edge := &fn.Irq{
		Func:         fn.Func{Name: "edge"},
		OutTrigger:   "Edge",
		AddEnable:    true,
		EnableAccess: types.MakeSingleOneRegAccess(0, 1, 1),
	}
	block := fn.Block{
		Func: fn.Func{Name: "main"},
		Irqs: []*fn.Irq{level, edge},
	}

	if err := Bus(&block); err != nil {
		t.Errorf("Bus() = %v, want nil", err)
	}

	edge.Access = types.MakeSingleOneRegAccess(0, 2, 1)
	want := `irq 'main.edge' must not have Access set when 'out-trigger' is "Edge", such irq does not require register`
	if err := Bus(&block); err == nil || err.Error() != want {
		t.Errorf("Bus() = %v, want %q", err, want)
	}

	block.Irqs = []*fn.Irq{level}
	block.Groups = []*fn.Group{{Func: fn.Func{Name: "g"}, Irqs: []*fn.Irq{edge}}}
	edge.Access = types.Access{StartAddr: 1}
	want = `irq 'main.g.edge' must not have Access set when 'out-trigger' is "Edge", such irq does not require register`
	if err := Bus(&block); err == nil || err.Error() != want {
		t.Errorf("Bus() = %v, want %q", err, want)
	}
}
