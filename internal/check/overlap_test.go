package check

import (
	"fmt"
	"testing"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"
)

func TestBlockAccesses(t *testing.T) {
	types.Init(32)

	type field struct {
		kind        string
		control     bool
		writable    bool
		writeSuffix string // A write to the IRQ flag register triggers its clear control.
	}

	// Keep the order used by blockAccesses so the names in errors are predictable.
	fields := []field{
		{kind: "config", writable: true},
		{kind: "irq", writable: true, writeSuffix: ".clear"},
		{kind: "irq enable", writable: true},
		{kind: "irq clear", control: true},
		{kind: "mask", writable: true},
		{kind: "proc param", writable: true},
		{kind: "proc return"},
		{kind: "proc call", control: true},
		{kind: "proc exit", control: true},
		{kind: "static"},
		{kind: "status"},
		{kind: "stream param", writable: true},
		{kind: "stream return"},
		{kind: "stream strobe", control: true},
		{kind: "group config", writable: true},
		{kind: "group irq"},
		{kind: "group irq enable", writable: true},
		{kind: "group irq clear", control: true},
		{kind: "group mask", writable: true},
		{kind: "group static"},
		{kind: "group status"},
		{kind: "group param", writable: true},
		{kind: "group return"},
	}

	type placement struct {
		name   string
		access types.Access
	}

	first := types.MakeSingleOneRegAccess(3, 2, 8)                                 // bits 2 through 9
	overlap := placement{"overlap", types.MakeSingleOneRegAccess(3, 6, 8)}         // bits 6 through 13
	adjacent := placement{"adjacent bits", types.MakeSingleOneRegAccess(3, 10, 8)} // bits 10 through 17
	separate := placement{"separate registers", types.MakeSingleOneRegAccess(4, 2, 8)}

	check := func(a, b field, second placement, wantLocation string) {
		t.Run(second.name+"/"+a.kind+"/"+b.kind, func(t *testing.T) {
			block := fn.Block{Func: fn.Func{Name: "main"}}
			left := addOverlapField(&block, a.kind, "a", first)
			right := addOverlapField(&block, b.kind, "b", second.access)

			err := Bus(&block)
			var want string
			switch {
			case wantLocation != "":
				want = fmt.Sprintf("accesses of 'main.%s' and 'main.%s' overlap at %s", left, right, wantLocation)
			case second == adjacent && (a.kind == "config" || a.kind == "mask") && b.writable:
				want = fmt.Sprintf("%s 'main.a' cannot share register 3 with 'main.%s' because both are writable", a.kind, right+b.writeSuffix)
			case second == adjacent && b.kind == "mask" && a.writable:
				want = fmt.Sprintf("mask 'main.b' cannot share register 3 with 'main.%s' because both are writable", left+a.writeSuffix)
			default:
				if err != nil {
					t.Errorf("Bus() = %v, want nil", err)
				}
				return
			}

			if err == nil || err.Error() != want {
				t.Errorf("Bus() = %v, want %q", err, want)
			}
		})
	}

	for i, a := range fields {
		for _, b := range fields[i:] {
			check(a, b, separate, "")

			// A standalone control reserves the whole register.
			switch {
			case a.control && b.control:
				check(a, b, overlap, "register 3")
				check(a, b, adjacent, "register 3")
			case a.control:
				check(a, b, overlap, "register 3, bits 6:13")
				check(a, b, adjacent, "register 3, bits 10:17")
			case b.control:
				check(a, b, overlap, "register 3, bits 2:9")
				check(a, b, adjacent, "register 3, bits 2:9")
			default:
				check(a, b, overlap, "register 3, bits 6:9")
				check(a, b, adjacent, "")
			}
		}
	}
}

// addOverlapField adds one functionality and returns its expected name in errors.
func addOverlapField(block *fn.Block, kind, name string, access types.Access) string {
	f := fn.Func{Name: name}
	addr := access.StartAddr
	params := []*fn.Param{{Func: fn.Func{Name: "arg"}, Access: access}}
	returns := []*fn.Return{{Func: fn.Func{Name: "result"}, Access: access}}

	switch kind {
	case "config":
		block.Configs = append(block.Configs, &fn.Config{Func: f, Access: access})
		return name
	case "irq":
		block.Irqs = append(block.Irqs, &fn.Irq{Func: f, Access: access, ClearAddr: &addr})
		return name
	case "irq enable":
		block.Irqs = append(block.Irqs, &fn.Irq{Func: f, EnableAccess: access})
		return name + ".enable"
	case "irq clear":
		block.Irqs = append(block.Irqs, &fn.Irq{Func: f, ClearAddr: &addr})
		return name + ".clear"
	case "mask":
		block.Masks = append(block.Masks, &fn.Mask{Func: f, Access: access})
		return name
	case "proc param":
		block.Procs = append(block.Procs, &fn.Proc{Func: f, Params: params, CallAddr: &addr})
		return name + ".arg"
	case "proc return":
		block.Procs = append(block.Procs, &fn.Proc{Func: f, Returns: returns, ExitAddr: &addr})
		return name + ".result"
	case "proc call":
		block.Procs = append(block.Procs, &fn.Proc{Func: f, CallAddr: &addr, ExitAddr: &addr})
		return name + ".call"
	case "proc exit":
		block.Procs = append(block.Procs, &fn.Proc{Func: f, ExitAddr: &addr})
		return name + ".exit"
	case "static":
		block.Statics = append(block.Statics, &fn.Static{Func: f, Access: access})
		return name
	case "status":
		block.Statuses = append(block.Statuses, &fn.Status{Func: f, Access: access})
		return name
	case "stream param":
		block.Streams = append(block.Streams, &fn.Stream{Func: f, Params: params, StbAddr: addr})
		return name + ".arg"
	case "stream return":
		block.Streams = append(block.Streams, &fn.Stream{Func: f, Returns: returns, StbAddr: addr})
		return name + ".result"
	case "stream strobe":
		block.Streams = append(block.Streams, &fn.Stream{Func: f, StbAddr: addr})
		return name + ".strobe"
	}

	group := &fn.Group{Func: f}
	block.Groups = append(block.Groups, group)
	member := fn.Func{Name: "field"}

	switch kind {
	case "group config":
		group.Configs = []*fn.Config{{Func: member, Access: access}}
	case "group irq":
		group.Irqs = []*fn.Irq{{Func: member, Access: access}}
	case "group irq enable":
		group.Irqs = []*fn.Irq{{Func: member, EnableAccess: access}}
		return name + ".field.enable"
	case "group irq clear":
		group.Irqs = []*fn.Irq{{Func: member, ClearAddr: &addr}}
		return name + ".field.clear"
	case "group mask":
		group.Masks = []*fn.Mask{{Func: member, Access: access}}
	case "group static":
		group.Statics = []*fn.Static{{Func: member, Access: access}}
	case "group status":
		group.Statuses = []*fn.Status{{Func: member, Access: access}}
	case "group param":
		group.Params = params
		return name + ".arg"
	case "group return":
		group.Returns = returns
		return name + ".result"
	default:
		panic("unknown field kind: " + kind)
	}
	return name + ".field"
}
