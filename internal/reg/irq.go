package reg

import (
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/gap"
)

func regIrq(irq *fn.Irq, addr int64, gp *gap.Pool) int64 {
	// Edge outputs have no latched status to read or clear.
	if irq.OutTrigger == "Edge" {
		if !irq.AddEnable {
			return addr
		}
		if irq.IsArray {
			irq.EnableAccess = types.MakeArrayNRegsAccess(irq.Count, addr, 0, 1)
		} else {
			irq.EnableAccess = types.MakeSingleAccess(addr, 0, 1)
		}
		return addr + irq.EnableAccess.RegCount
	}

	if irq.IsArray {
		return regIrqArray(irq, addr)
	}
	return regIrqSingle(irq, addr, gp)
}

// Irq is potentially put into a gap only if it has no enable register and is explicitly cleared.
// In all other cases saving some address space is not worth the extra complexity.
//
// As irqs are registerified as the last ones, the function doesn't add any gap to the pool.
func regIrqSingle(irq *fn.Irq, addr int64, gp *gap.Pool) int64 {
	if !irq.AddEnable && irq.Clear == "Explicit" {
		if g, ok := gp.GetSingle(1, gap.ReadWrite); ok {
			irq.Access = types.MakeSingleAccess(g.Addr, g.StartBit, 1)
			clrAddr := g.Addr
			irq.ClearAddr = &clrAddr
			return addr
		}
	}

	irq.Access = types.MakeSingleAccess(addr, 0, 1)
	if irq.AddEnable {
		if irq.Clear == "On Read" {
			// Reading the enable bit must not clear a pending IRQ.
			irq.EnableAccess = types.MakeSingleAccess(addr+1, 0, 1)
		} else {
			irq.EnableAccess = types.MakeSingleAccess(addr, 1, 1)
		}
		addr++
	}
	if irq.Clear == "Explicit" {
		clrAddr := addr
		irq.ClearAddr = &clrAddr
	}

	addr++

	return addr
}

func regIrqArray(irq *fn.Irq, addr int64) int64 {
	panic("unimplemented")
}
